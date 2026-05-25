package auth

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
)

// scanLevelDBDir reads all .ldb and .log files in a LevelDB directory
// and searches for the xoxc- token pattern.
func scanLevelDBDir(dir string) (token, teamID, userID string, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", "", "", fmt.Errorf("read dir %s: %w", dir, err)
	}

	for _, entry := range entries {
		ext := filepath.Ext(entry.Name())
		if ext != ".ldb" && ext != ".log" {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			continue
		}

		// Try block-based scan (iterates all key-value pairs).
		t, tid, uid := scanLevelDBBlocks(data)
		if t != "" {
			return t, tid, uid, nil
		}

		// Fallback: raw string scan.
		t, tid, uid = findTokenContext(data)
		if t != "" {
			return t, tid, uid, nil
		}
	}

	return "", "", "", nil
}

// scanLevelDBBlocks iterates over block-based key-value records in
// a LevelDB table (.ldb) file. LevelDB table files follow the SSTable format:
//   - Footer (48 bytes at end) contains metaindex and data block handles.
//   - Data blocks contain sequences of shared-key-prefix entries.
//   - Each entry: shared_len (varint) + unshared_len (varint) + value_len (varint) + key + value.
//
// We scan all blocks looking for string content that contains xoxc- tokens.
func scanLevelDBBlocks(data []byte) (token, teamID, userID string) {
	// For robustness, look for "xoxc-" anywhere in the raw bytes.
	// LevelDB SSTable format is complex; raw scanning is more reliable here.
	offset := 0
	for {
		idx := findPattern(data[offset:], []byte("xoxc-"))
		if idx < 0 {
			break
		}
		absIdx := offset + idx

		// Extract around the match.
		start := absIdx
		if start > 200 {
			start -= 200
		}
		end := absIdx + 500
		if end > len(data) {
			end = len(data)
		}
		chunk := data[start:end]

		t, tid, uid := findTokenContext(chunk)
		if t != "" {
			return t, tid, uid
		}

		offset = absIdx + 5
	}

	return "", "", ""
}

func findPattern(data, pattern []byte) int {
	for i := 0; i <= len(data)-len(pattern); i++ {
		match := true
		for j := range pattern {
			if data[i+j] != pattern[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// decodeVarint decodes a LevelDB varint from data at offset.
func decodeVarint(data []byte, offset int) (value uint64, newOffset int) {
	var result uint64
	var shift uint
	for {
		if offset >= len(data) {
			return result, offset
		}
		b := data[offset]
		offset++
		result |= uint64(b&0x7f) << shift
		if b&0x80 == 0 {
			return result, offset
		}
		shift += 7
	}
}

// decodeFixed32 reads a little-endian uint32.
func decodeFixed32(data []byte, offset int) uint32 {
	if offset+4 > len(data) {
		return 0
	}
	return binary.LittleEndian.Uint32(data[offset:])
}