package service

import (
	"context"
	"fmt"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// AuthenticationDomainService contains the business logic for authentication operations.
// It operates on domain entities and implements authentication business rules.
type AuthenticationDomainService struct {
	authRepository domain.AuthenticationRepository
	userRepository domain.UserRepository
}

// NewAuthenticationDomainService creates a new AuthenticationDomainService.
func NewAuthenticationDomainService(authRepository domain.AuthenticationRepository, userRepository domain.UserRepository) *AuthenticationDomainService {
	return &AuthenticationDomainService{
		authRepository: authRepository,
		userRepository: userRepository,
	}
}

// GenerateToken creates a new authentication token for the given user.
func (s *AuthenticationDomainService) GenerateToken(ctx context.Context, user *domain.User) (string, error) {
	if user == nil || user.ID == "" {
		return "", domain.ErrInvalidData
	}

	return s.authRepository.GenerateAccessToken(ctx, user)
}

// Authenticate returns the user behind a token. The user is loaded on every call, so a
// role change, a deletion or a logout takes effect before the token expires.
func (s *AuthenticationDomainService) Authenticate(ctx context.Context, token string) (*domain.AuthenticatedUser, error) {
	claims, err := s.authRepository.ValidateAccessToken(ctx, token)
	if err != nil {
		return nil, err
	}

	user, err := s.userRepository.GetUserByID(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("load authenticated user: %w", err)
	}
	if user == nil || user.Role == nil {
		return nil, fmt.Errorf("%w: user or role no longer exists", domain.ErrInvalidToken)
	}
	if user.SessionVersion != claims.SessionVersion {
		return nil, fmt.Errorf("%w: session was revoked", domain.ErrInvalidToken)
	}

	// Tokens are issued only after a passkey was verified, and they are never renewed
	return &domain.AuthenticatedUser{
		ID: user.ID, Username: user.Username, Role: user.Role.Name, AuthenticatedAt: claims.IssuedAt,
	}, nil
}

// RevokeSessions invalidates every token issued to the user so far.
func (s *AuthenticationDomainService) RevokeSessions(ctx context.Context, userID string) error {
	return s.userRepository.RevokeSessions(ctx, userID)
}
