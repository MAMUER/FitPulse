package jwt

import (
	"time"

	"github.com/MAMUER/project/internal/auth/claims"
)

type JWTAdapter struct {
	privateKeyPEM string
	publicKeyPEM  string
}

func NewJWTAdapter(privateKeyPEM, publicKeyPEM string) *JWTAdapter {
	return &JWTAdapter{
		privateKeyPEM: privateKeyPEM,
		publicKeyPEM:  publicKeyPEM,
	}
}

func (a *JWTAdapter) GenerateAccessToken(userID, email, role string, ttl time.Duration) (string, error) {
	return GenerateAccessToken(userID, email, role, a.privateKeyPEM, ttl)
}

func (a *JWTAdapter) GenerateRefreshToken() string {
	return GenerateRefreshToken()
}

func (a *JWTAdapter) ValidateAccessToken(token string) (*claims.Claims, error) {
	return ValidateAccessToken(token, a.publicKeyPEM)
}

func (a *JWTAdapter) ComputeTokenFingerprint(token string) string {
	return ComputeTokenFingerprint(token)
}

func (a *JWTAdapter) PublicKeyPEMToJWKS(publicKeyPEM string) ([]byte, error) {
	return PublicKeyPEMToJWKS(publicKeyPEM)
}

func (a *JWTAdapter) PublicKeyPEM() string {
	return a.publicKeyPEM
}
