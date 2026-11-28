// Пакет password — хеширование и проверка паролей.
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argon2idParams = "m=65536,t=3,p=1"
	saltLength     = 16
	keyLength      = 32
	argon2Time     = 3
	argon2Memory   = 64 * 1024
	argon2Threads  = 1
)

func HashArgon2id(plain string) (string, error) {
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	hash := argon2.IDKey([]byte(plain), salt, argon2Time, argon2Memory, argon2Threads, keyLength)

	return "$argon2id$v=19$" + argon2idParams + "$" +
		base64.RawStdEncoding.EncodeToString(salt) + "$" +
		base64.RawStdEncoding.EncodeToString(hash), nil
}

func VerifyArgon2id(stored, plain string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) == 0 {
		return false
	}

	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(hash) == 0 || len(hash) > keyLength {
		return false
	}

	hashLen := len(hash)
	if uint64(hashLen) > uint64(^uint32(0)) {
		return false
	}

	computed := argon2.IDKey([]byte(plain), salt, argon2Time, argon2Memory, argon2Threads, uint32(hashLen))

	return subtle.ConstantTimeCompare(hash, computed) == 1
}
