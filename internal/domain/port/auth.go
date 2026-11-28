package port

import (
	"time"

	"github.com/MAMUER/project/internal/auth/claims"
)

// TokenProvider — порт аутентификации (JWT).
type TokenProvider interface {
	GenerateAccessToken(userID, email, role string, ttl time.Duration) (string, error)
	GenerateRefreshToken() string
	ValidateAccessToken(token string) (*claims.Claims, error)
	ComputeTokenFingerprint(token string) string
	PublicKeyPEMToJWKS(publicKeyPEM string) ([]byte, error)
	PublicKeyPEM() string
}
