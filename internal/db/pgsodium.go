package db

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/MAMUER/project/internal/sanitize"
)

var pgsodiumKeyID int64 = 1

var testEncryptionKey []byte

func SetTestEncryptionKey(key []byte) {
	testEncryptionKey = key
}

func ResetTestEncryptionKey() {
	testEncryptionKey = nil
}

func SetPgsodiumKeyID(id int64) {
	if id > 0 {
		pgsodiumKeyID = id
	}
}

func ResetPgsodiumKeyID() {
	pgsodiumKeyID = 0
}

var lastSetPgsodiumKeyIDForTest int64

func SetPgsodiumKeyIDForTest(id int64) {
	if id > 0 {
		pgsodiumKeyID = id
	}
	lastSetPgsodiumKeyIDForTest = id
}

func ResetLastSetPgsodiumKeyIDForTest() {
	lastSetPgsodiumKeyIDForTest = 0
}

func GetLastSetPgsodiumKeyIDForTest() int64 {
	return lastSetPgsodiumKeyIDForTest
}

func PgsodiumKeyID() int64 {
	return pgsodiumKeyID
}

const pgsodiumKeyringName = "fitpulse_pii"

func PgsodiumKeyringName() string {
	return pgsodiumKeyringName
}

func BlindIndex(plaintext string) string {
	s := strings.ToLower(sanitize.String(plaintext))
	if s == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func NicknameHash(nickname string) string {
	return BlindIndex(nickname)
}

var GenerateNonce = func() ([]byte, error) {
	nonce := make([]byte, 12)
	_, err := rand.Read(nonce)
	return nonce, err
}

func PgsodiumRandomEncryptParam(plaintextParam, nonceParam int) string {
	return fmt.Sprintf("pgsodium.crypto_aead_aegis256_encrypt($%d::text, '', %d, $%d)", plaintextParam, pgsodiumKeyID, nonceParam)
}

func PgsodiumDecryptParam(ciphertextColumn, nonceColumn, alias string) string {
	return fmt.Sprintf("convert_from(pgsodium.crypto_aead_aegis256_decrypt(%s, '', %d, %s), 'UTF8') AS %s", ciphertextColumn, pgsodiumKeyID, nonceColumn, alias)
}

func PgsodiumDecryptNullableParam(ciphertextColumn, nonceColumn, alias string) string {
	decrypt := fmt.Sprintf(
		"pgsodium.crypto_aead_aegis256_decrypt(%s, '', %d, %s)",
		ciphertextColumn, pgsodiumKeyID, nonceColumn,
	)
	return fmt.Sprintf("CASE WHEN %s IS NULL THEN NULL ELSE convert_from(%s, 'UTF8') END AS %s", ciphertextColumn, decrypt, alias)
}

func PgsodiumRefreshTokenInsertQuery() string {
	return fmt.Sprintf(`INSERT INTO refresh_tokens (token_hash, token_encrypted, token_nonce, user_id, expires_at) VALUES ($1, %s, $4, $5)`, PgsodiumRandomEncryptParam(2, 3))
}

func PgsodiumRefreshTokenSelectQuery() string {
	return fmt.Sprintf(`SELECT id, user_id, %s, revoked, expires_at, created_at FROM refresh_tokens WHERE token_hash = $1 AND revoked = FALSE AND expires_at > NOW()`, PgsodiumDecryptParam("token_encrypted", "token_nonce", "token"))
}
