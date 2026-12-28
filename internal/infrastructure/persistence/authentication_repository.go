package persistence

import (
	"context"
	"fmt"

	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/pkg/jwt"
)

// AuthenticationRepository implements domain.AuthenticationRepository with signed JWTs.
type AuthenticationRepository struct {
	jwtService *jwt.JWTService
}

// NewAuthenticationRepository creates an AuthenticationRepository that signs with the given key.
func NewAuthenticationRepository(jwtSecret []byte) *AuthenticationRepository {
	return &AuthenticationRepository{jwtService: jwt.NewJWTService(jwtSecret, domain.SessionDuration)}
}

// GenerateAccessToken creates a new JWT access token for the given user.
func (r *AuthenticationRepository) GenerateAccessToken(_ context.Context, user *domain.User) (string, error) {
	return r.jwtService.GenerateToken(user.ID, user.SessionVersion)
}

// ValidateAccessToken verifies a JWT access token and returns its claims.
func (r *AuthenticationRepository) ValidateAccessToken(_ context.Context, token string) (*domain.TokenClaims, error) {
	claims, err := r.jwtService.ValidateToken(token)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrInvalidToken, err)
	}
	result := &domain.TokenClaims{UserID: claims.Subject, SessionVersion: claims.SessionVersion}
	if claims.IssuedAt != nil {
		result.IssuedAt = claims.IssuedAt.Time
	}
	return result, nil
}
