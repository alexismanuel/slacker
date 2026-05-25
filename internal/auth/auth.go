// Package auth extracts Slack credentials from the local Slack Desktop cache.
//
// It reads the xoxc- token from the LevelDB Local Storage and decrypts the
// d= cookie from Chromium's encrypted Cookies database using the macOS Keychain.
package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/crypto/pbkdf2"
)

// Credentials holds the Slack desktop session tokens.
type Credentials struct {
	XoxcToken string
	DCookie   string
	TeamID    string
	TeamName  string
	UserID    string
}

// slackDir returns the Slack Desktop data directory path.
func slackDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(home, "Library", "Application Support", "Slack")
	if _, err := os.Stat(p); err != nil {
		return "", fmt.Errorf("slack desktop data not found at %s: %w", p, err)
	}
	return p, nil
}

// keychainPassword retrieves the Slack Safe Storage password from the macOS Keychain.
func keychainPassword() (string, error) {
	// Try "Slack Safe Storage" first (newer versions), then "Slack"
	for _, name := range []string{"Slack Safe Storage", "Slack"} {
		out, err := os.ReadFile("/dev/null") // placeholder
		_ = out
		cmd := execCommand("security", "find-generic-password", "-w", "-s", name)
		result, err := cmd.Output()
		if err == nil {
			return strings.TrimSpace(string(result)), nil
		}
	}
	return "", fmt.Errorf("could not find Slack password in Keychain")
}

// decryptV10Cookie decrypts a Chromium v10-encrypted cookie value.
// Format: "v10" (3 bytes) + IV (16 bytes of 0x20) + ciphertext (AES-128-CBC, PKCS5 padded).
// Key derived via PBKDF2-HMAC-SHA1(keychain_password, "saltysalt", 1003 iterations, 16 bytes).
func decryptV10Cookie(encrypted []byte, keychainPass string) (string, error) {
	if len(encrypted) < 3 || string(encrypted[:3]) != "v10" {
		return "", fmt.Errorf("unsupported cookie encryption version")
	}

	key := pbkdf2.Key([]byte(keychainPass), []byte("saltysalt"), 1003, 16, sha1.New)
	iv := make([]byte, 16) // all zeros
	for i := range iv {
		iv[i] = 0x20 // space character, which is 0x20
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}

	ct := encrypted[3:]
	if len(ct)%aes.BlockSize != 0 {
		return "", fmt.Errorf("ciphertext not a multiple of block size")
	}

	mode := cipher.NewCBCDecrypter(block, iv)
	pt := make([]byte, len(ct))
	mode.CryptBlocks(pt, ct)

	// Remove PKCS5 padding.
	if len(pt) == 0 {
		return "", fmt.Errorf("empty plaintext after decryption")
	}
	padLen := int(pt[len(pt)-1])
	if padLen > aes.BlockSize || padLen > len(pt) {
		return "", fmt.Errorf("invalid padding length %d", padLen)
	}
	pt = pt[:len(pt)-padLen]

	return string(pt), nil
}

// readDBCookie reads the encrypted "d" cookie from Slack's Cookies SQLite DB
// and decrypts it using the macOS Keychain.
func readDBCookie(slackDir string) (string, error) {
	dbPath := filepath.Join(slackDir, "Cookies")
	if _, err := os.Stat(dbPath); err != nil {
		return "", fmt.Errorf("cookies db not found at %s: %w", dbPath, err)
	}

	// Query the encrypted cookie value using our embedded SQLite reader.
	encrypted, err := readCookieFromDB(dbPath)
	if err != nil {
		return "", fmt.Errorf("read cookie from db: %w", err)
	}

	pass, err := keychainPassword()
	if err != nil {
		return "", fmt.Errorf("get keychain password: %w", err)
	}

	decrypted, err := decryptV10Cookie(encrypted, pass)
	if err != nil {
		return "", fmt.Errorf("decrypt cookie: %w", err)
	}

	return strings.TrimSpace(decrypted), nil
}

var xoxcRe = regexp.MustCompile(`xoxc-[A-Za-z0-9-/]+`)

// readXoxcToken scans Slack's Local Storage LevelDB for the xoxc- token.
func readXoxcToken(slackDir string) (token string, teamID string, userID string, err error) {
	ldbDir := filepath.Join(slackDir, "Local Storage", "leveldb")
	token, teamID, userID, err = scanLevelDBDir(ldbDir)
	if err != nil {
		return "", "", "", fmt.Errorf("scan leveldb: %w", err)
	}
	if token == "" {
		return "", "", "", fmt.Errorf("xoxc token not found in Slack Local Storage")
	}
	return token, teamID, userID, nil
}

// ReadCredentials extracts all Slack desktop credentials.
func ReadCredentials() (*Credentials, error) {
	dir, err := slackDir()
	if err != nil {
		return nil, err
	}

	xoxc, teamID, userID, err := readXoxcToken(dir)
	if err != nil {
		return nil, err
	}

	d, err := readDBCookie(dir)
	if err != nil {
		return nil, fmt.Errorf("read d cookie: %w", err)
	}

	// Trim any garbage before the xoxd- prefix from decryption padding.
	d = trimDCookie(d)

	return &Credentials{
		XoxcToken: xoxc,
		DCookie:   d,
		TeamID:    teamID,
		UserID:    userID,
	}, nil
}

// trimDCookie removes any bytes before the xoxd- prefix.
func trimDCookie(raw string) string {
	idx := strings.Index(raw, "xoxd-")
	if idx > 0 {
		return raw[idx:]
	}
	return raw
}

// FormatDCookie URL-encodes special characters in the d cookie value
// and strips any non-printable bytes so it can be sent as a Cookie header.
func FormatDCookie(raw string) string {
	var b strings.Builder
	b.Grow(len(raw))
	for _, r := range raw {
		switch r {
		case '+':
			b.WriteString("%2B")
		case '/':
			b.WriteString("%2F")
		case '=':
			b.WriteString("%3D")
		default:
			if r >= 0x20 && r < 0x7f {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

// parseTeamName extracts the team name from the Local Storage LevelDB.
func parseTeamName(data []byte) string {
	// Look for JSON-like team name near token data.
	// Pattern: "name":"TeamName"
	idx := strings.Index(string(data), `"name":"`)
	if idx < 0 {
		return ""
	}
	rest := string(data)[idx+len(`"name":"`):]
	end := strings.IndexByte(rest, '"')
	if end < 0 {
		return ""
	}
	return rest[:end]
}

// findTokenContext extracts the xoxc token and surrounding metadata from raw bytes.
func findTokenContext(data []byte) (token, teamID, userID string) {
	s := string(data)

	// Find xoxc token.
	m := xoxcRe.FindString(s)
	if m == "" {
		return "", "", ""
	}
	token = m

	// Extract team_id near the token.
	teamRe := regexp.MustCompile(`"team_id":"([A-Z0-9]+)"`)
	if sm := teamRe.FindStringSubmatch(s); len(sm) > 1 {
		teamID = sm[1]
	}

	// Extract user_id near the token.
	userRe := regexp.MustCompile(`"user_id":"([A-Z0-9]+)"`)
	if sm := userRe.FindStringSubmatch(s); len(sm) > 1 {
		userID = sm[1]
	}

	return token, teamID, userID
}

// readU16LE reads a little-endian uint16 from data at offset.
func readU16LE(data []byte, offset int) uint16 {
	return binary.LittleEndian.Uint16(data[offset:])
}