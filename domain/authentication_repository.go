package domain

import (
	"context"
)

// AuthenticationRepository defines the interface for issuing and verifying access tokens.
// This port belongs in the domain layer
type AuthenticationRepository interface {
	// GenerateAccessToken creates a new access token for the given user
	GenerateAccessToken(ctx context.Context, user *User) (string, error)

	// ValidateAccessToken verifies a token and returns its claims. It returns an
	// error wrapping ErrInvalidToken if the token must not be accepted.
	ValidateAccessToken(ctx context.Context, token string) (*TokenClaims, error)
}
