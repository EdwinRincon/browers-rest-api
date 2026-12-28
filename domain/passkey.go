package domain

import (
	"context"
	"encoding/json"
	"time"
)

// Passkey is a credential that a user registered on one of their devices.
type Passkey struct {
	ID           string
	UserID       string
	CredentialID []byte
	Name         string
	// Record is the credential as PasskeyVerifier stores it: the public key and its counters.
	Record     []byte
	CreatedAt  time.Time
	LastUsedAt *time.Time
}

// Invitation lets a user register a passkey without having one. It can be used once.
type Invitation struct {
	UserID string
	// TokenHash is stored instead of the token, so a leaked database gives no access.
	TokenHash string
	ExpiresAt time.Time
}

// ChallengePurpose is the operation that a challenge was issued for.
type ChallengePurpose string

const (
	ChallengeLogin      ChallengePurpose = "login"
	ChallengeInvitation ChallengePurpose = "invitation"
	ChallengeAddPasskey ChallengePurpose = "add_passkey"
)

// AuthChallenge is the server side of a passkey operation in progress. It can be used once.
type AuthChallenge struct {
	ID        string
	Purpose   ChallengePurpose
	UserID    string // Empty when a login does not know the user yet
	Session   []byte
	ExpiresAt time.Time
}

// PasskeyRepository stores passkeys.
type PasskeyRepository interface {
	ListByUserID(ctx context.Context, userID string) ([]Passkey, error)
	Create(ctx context.Context, passkey *Passkey) error
	// RecordUse saves the credential record that the latest login returned.
	RecordUse(ctx context.Context, credentialID, record []byte, usedAt time.Time) error
	// DeleteUnlessLast returns ErrRecordNotFound or ErrLastPasskey if it deleted nothing.
	DeleteUnlessLast(ctx context.Context, userID, id string) error
}

// InvitationRepository stores the invitations. Each user has one at most.
type InvitationRepository interface {
	// Replace stores the invitation and cancels the previous one of the same user.
	Replace(ctx context.Context, invitation *Invitation) error
	// GetByTokenHash returns nil if there is no unexpired invitation with the hash.
	GetByTokenHash(ctx context.Context, tokenHash string, now time.Time) (*Invitation, error)
	// Redeem consumes the invitation, makes the passkey the only one of its user and
	// revokes their sessions. It returns ErrInvalidInvitation if it was already used.
	Redeem(ctx context.Context, tokenHash string, now time.Time, passkey *Passkey) error
}

// AuthChallengeRepository stores the passkey operations in progress.
type AuthChallengeRepository interface {
	Create(ctx context.Context, challenge *AuthChallenge) error
	// Take returns the challenge and deletes it, or returns nil if it cannot be used.
	Take(ctx context.Context, id string, purpose ChallengePurpose, now time.Time) (*AuthChallenge, error)
}

// PasskeyOwner loads the user with the given ID and their passkeys. It returns
// ErrRecordNotFound if the user does not exist.
type PasskeyOwner func(userID string) (*User, []Passkey, error)

// VerifiedLogin is the outcome of a login with a valid passkey.
type VerifiedLogin struct {
	UserID       string
	CredentialID []byte
	Record       []byte
}

// PasskeyVerifier implements the cryptographic part of passkeys (WebAuthn). The options go
// to the browser; the session stays on the server until the operation finishes. Responses
// that must not be accepted produce an error wrapping ErrInvalidPasskey.
type PasskeyVerifier interface {
	BeginRegistration(user *User, existing []Passkey) (options json.RawMessage, session []byte, err error)
	FinishRegistration(user *User, existing []Passkey, session, response []byte) (*Passkey, error)
	// BeginLogin accepts any passkey if user is nil, or else only those of the user.
	BeginLogin(user *User, passkeys []Passkey) (options json.RawMessage, session []byte, err error)
	FinishLogin(session, response []byte, owner PasskeyOwner) (*VerifiedLogin, error)
}
