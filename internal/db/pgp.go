package db

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/MAMUER/project/internal/config"
	"github.com/MAMUER/project/internal/sanitize"
)

var encryptionKey = func() []byte {
	key := config.GetEnv("DB_ENCRYPTION_KEY", "")
	if key == "" {
		return nil
	}
	if len(key) == 64 && isHex(key) {
		b, err := hex.DecodeString(key)
		if err == nil {
			return b
		}
	}
	return []byte(key)
}()

func isHex(s string) bool {
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9':
		case c >= 'a' && c <= 'f':
		case c >= 'A' && c <= 'F':
		default:
			return false
		}
	}
	return true
}

func EncryptionKey() []byte {
	if testEncryptionKey != nil {
		return testEncryptionKey
	}
	return encryptionKey
}

func EmailHash(email string) string {
	s := strings.ToLower(sanitize.String(email))
	if s == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
