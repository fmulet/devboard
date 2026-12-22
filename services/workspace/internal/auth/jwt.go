// Package auth provides JWT authentication for the API.
package auth

import (
	"errors"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

// ErrTokenExpired is returned when the token has expired.
var ErrTokenExpired = errors.New("token expired")

// ErrTokenInvalid is returned when the token is invalid.
var ErrTokenInvalid = errors.New("token invalid")

// Claims holds the JWT claims for a user.
type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// JWTConfig holds the configuration for JWT authentication.
type JWTConfig struct {
	secretKey []byte
}

func NewTokenVerifier(secretKey []byte) (*JWTConfig, error) {
	if len(secretKey) < 32 {
		return nil, fmt.Errorf("secret key must be least 32 bytes, has %d", len(secretKey))
	}
	return &JWTConfig{secretKey: secretKey}, nil
}

// VerifyToken verifies the given token and returns the claims if valid.
func (m *JWTConfig) VerifyToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Method)
		}
		return m.secretKey, nil
	}, jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithIssuer("devboard"))
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}

		return nil, ErrTokenInvalid
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrTokenInvalid
	}
	return claims, nil
}
