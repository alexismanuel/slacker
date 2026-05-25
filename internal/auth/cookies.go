package auth

//go:generate go run github.com/maxbrunsfeld/Counterfeiter/v6 . CommandRunner

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"

	_ "modernc.org/sqlite"
)

// CommandRunner abstracts exec.Command for testing.
type CommandRunner interface {
	Output() ([]byte, error)
}

// realCommand wraps exec.Cmd to implement CommandRunner.
type realCommand struct {
	*exec.Cmd
}

func (c *realCommand) Output() ([]byte, error) {
	return c.Cmd.Output()
}

// execCommand creates a real command runner.
var execCommand = func(name string, args ...string) CommandRunner {
	return &realCommand{Cmd: exec.Command(name, args...)}
}

// readCookieFromDB reads the encrypted "d" cookie value from Slack's Cookies SQLite database.
func readCookieFromDB(dbPath string) ([]byte, error) {
	// Make a temp copy since SQLite requires exclusive access and the original may be locked.
	tmp, err := os.CreateTemp("", "slack-cookies-*.db")
	if err != nil {
		return nil, fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	tmp.Close()

	// Copy the database.
	data, err := os.ReadFile(dbPath)
	if err != nil {
		return nil, fmt.Errorf("read cookies db: %w", err)
	}
	if err := os.WriteFile(tmpPath, data, 0o600); err != nil {
		return nil, fmt.Errorf("write temp db: %w", err)
	}

	db, err := sql.Open("sqlite", tmpPath)
	if err != nil {
		return nil, fmt.Errorf("open temp db: %w", err)
	}
	defer db.Close()

	var hexVal string
	err = db.QueryRow(
		"SELECT hex(encrypted_value) FROM cookies WHERE name = 'd' AND host_key LIKE '%slack%'",
	).Scan(&hexVal)
	if err != nil {
		return nil, fmt.Errorf("query d cookie: %w", err)
	}

	decoded, err := hexDecode(hexVal)
	if err != nil {
		return nil, fmt.Errorf("decode hex: %w", err)
	}

	return decoded, nil
}

func hexDecode(s string) ([]byte, error) {
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("hex string has odd length")
	}
	b := make([]byte, len(s)/2)
	for i := range b {
		var hi, lo byte
		switch {
		case s[2*i] >= '0' && s[2*i] <= '9':
			hi = s[2*i] - '0'
		case s[2*i] >= 'A' && s[2*i] <= 'F':
			hi = s[2*i] - 'A' + 10
		case s[2*i] >= 'a' && s[2*i] <= 'f':
			hi = s[2*i] - 'a' + 10
		default:
			return nil, fmt.Errorf("invalid hex char %c", s[2*i])
		}
		switch {
		case s[2*i+1] >= '0' && s[2*i+1] <= '9':
			lo = s[2*i+1] - '0'
		case s[2*i+1] >= 'A' && s[2*i+1] <= 'F':
			lo = s[2*i+1] - 'A' + 10
		case s[2*i+1] >= 'a' && s[2*i+1] <= 'f':
			lo = s[2*i+1] - 'a' + 10
		default:
			return nil, fmt.Errorf("invalid hex char %c", s[2*i+1])
		}
		b[i] = hi<<4 | lo
	}
	return b, nil
}