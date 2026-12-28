package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const issuer = "browersfc-api"

// ErrInvalidToken is returned for any token that must not be accepted.
var ErrInvalidToken = errors.New("invalid token")

// AppClaims identifies a user session. It carries no role or personal data: the
// token is readable by anyone who holds it, and roles can change before it expires.
type AppClaims struct {
	SessionVersion uint64 `json:"sv"`
	jwt.RegisteredClaims
}

// JWTService signs and validates access tokens.
type JWTService struct {
	secretKey []byte
	lifetime  time.Duration
	parser    *jwt.Parser
}

// NewJWTService creates a JWTService that signs with the given key. Its tokens
// expire after the given time.
func NewJWTService(secretKey []byte, lifetime time.Duration) *JWTService {
	return &JWTService{
		secretKey: secretKey,
		lifetime:  lifetime,
		parser: jwt.NewParser(
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithIssuer(issuer),
			jwt.WithExpirationRequired(),
			jwt.WithIssuedAt(),
		),
	}
}

// GenerateToken creates a signed token for a user session.
func (s *JWTService) GenerateToken(userID string, sessionVersion uint64) (string, error) {
	now := time.Now()
	claims := &AppClaims{
		SessionVersion: sessionVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.lifetime)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secretKey)
}

// ValidateToken verifies a token and returns its claims.
func (s *JWTService) ValidateToken(tokenString string) (*AppClaims, error) {
	claims := &AppClaims{}
	_, err := s.parser.ParseWithClaims(tokenString, claims, func(*jwt.Token) (any, error) {
		return s.secretKey, nil
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}
	if claims.Subject == "" {
		return nil, fmt.Errorf("%w: missing subject", ErrInvalidToken)
	}
	return claims, nil
}
