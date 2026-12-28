package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/EdwinRincon/browersfc-api/domain"
)

const (
	challengeLifetime  = 5 * time.Minute
	invitationLifetime = 24 * time.Hour

	invitationTokenBytes = 32
	maxPasskeyNameLength = 50
	maxPasskeysPerUser   = 10
)

// Ceremony is a passkey operation that the browser has to complete.
type Ceremony struct {
	ChallengeID string
	Options     json.RawMessage
}

// PasskeyDomainService contains the rules to log in with passkeys and to get the first one.
type PasskeyDomainService struct {
	users       domain.UserRepository
	passkeys    domain.PasskeyRepository
	invitations domain.InvitationRepository
	challenges  domain.AuthChallengeRepository
	verifier    domain.PasskeyVerifier
	now         func() time.Time
}

// NewPasskeyDomainService creates a new PasskeyDomainService.
func NewPasskeyDomainService(
	users domain.UserRepository,
	passkeys domain.PasskeyRepository,
	invitations domain.InvitationRepository,
	challenges domain.AuthChallengeRepository,
	verifier domain.PasskeyVerifier,
) *PasskeyDomainService {
	return &PasskeyDomainService{
		users: users, passkeys: passkeys, invitations: invitations, challenges: challenges,
		verifier: verifier, now: time.Now,
	}
}

// BeginLogin starts a login. The user is unknown until they choose a passkey, so the
// response reveals nothing about the accounts.
func (s *PasskeyDomainService) BeginLogin(ctx context.Context) (*Ceremony, error) {
	options, session, err := s.verifier.BeginLogin(nil, nil)
	if err != nil {
		return nil, err
	}
	return s.startCeremony(ctx, domain.ChallengeLogin, "", options, session)
}

// BeginReauthentication starts a login that only the given user can finish.
func (s *PasskeyDomainService) BeginReauthentication(ctx context.Context, userID string) (*Ceremony, error) {
	user, passkeys, err := s.loadOwner(ctx, userID)
	if err != nil {
		return nil, err
	}
	options, session, err := s.verifier.BeginLogin(user, passkeys)
	if err != nil {
		return nil, err
	}
	return s.startCeremony(ctx, domain.ChallengeLogin, userID, options, session)
}

// FinishLogin returns the user who completed the login or the reauthentication.
func (s *PasskeyDomainService) FinishLogin(ctx context.Context, challengeID string, response []byte) (*domain.User, error) {
	challenge, err := s.takeChallenge(ctx, challengeID, domain.ChallengeLogin)
	if err != nil {
		return nil, err
	}

	var user *domain.User
	login, err := s.verifier.FinishLogin(challenge.Session, response, func(userID string) (*domain.User, []domain.Passkey, error) {
		var passkeys []domain.Passkey
		var err error
		user, passkeys, err = s.loadOwner(ctx, userID)
		return user, passkeys, err
	})
	if errors.Is(err, domain.ErrRecordNotFound) {
		return nil, fmt.Errorf("%w: the user no longer exists", domain.ErrInvalidPasskey)
	}
	if err != nil {
		return nil, err
	}
	if user.Role == nil || !user.Role.IsAssignable() {
		return nil, fmt.Errorf("%w: the role of the user has no access", domain.ErrInvalidPasskey)
	}

	if err := s.passkeys.RecordUse(ctx, login.CredentialID, login.Record, s.now()); err != nil {
		return nil, err
	}
	return user, nil
}

// CreateInvitation returns a secret token that lets the user register a passkey. It
// cancels their previous invitation, but their passkeys keep working until it is used.
func (s *PasskeyDomainService) CreateInvitation(ctx context.Context, userID string) (token string, expiresAt time.Time, err error) {
	user, err := s.getUser(ctx, userID)
	if err != nil {
		return "", time.Time{}, err
	}
	if user.Role == nil || !user.Role.IsAssignable() {
		return "", time.Time{}, fmt.Errorf("%w: the role of the user has no access", domain.ErrInvalidData)
	}

	secret := make([]byte, invitationTokenBytes)
	if _, err := rand.Read(secret); err != nil {
		return "", time.Time{}, fmt.Errorf("generate invitation token: %w", err)
	}
	token = base64.RawURLEncoding.EncodeToString(secret)
	expiresAt = s.now().Add(invitationLifetime)

	err = s.invitations.Replace(ctx, &domain.Invitation{UserID: user.ID, TokenHash: hashToken(token), ExpiresAt: expiresAt})
	return token, expiresAt, err
}

// BeginInvitation starts the creation of the passkey of an invited user.
// The invitation stays valid, so the user can retry if their device fails.
func (s *PasskeyDomainService) BeginInvitation(ctx context.Context, token string) (*Ceremony, error) {
	user, err := s.invitedUser(ctx, token)
	if err != nil {
		return nil, err
	}
	// The new passkey replaces the previous ones, so any device is accepted
	options, session, err := s.verifier.BeginRegistration(user, nil)
	if err != nil {
		return nil, err
	}
	return s.startCeremony(ctx, domain.ChallengeInvitation, user.ID, options, session)
}

// FinishInvitation consumes the invitation. The new passkey replaces the previous ones and
// ends every session of the user, because an invitation is also how a lost device is replaced.
func (s *PasskeyDomainService) FinishInvitation(ctx context.Context, token, challengeID, name string, response []byte) (*domain.User, error) {
	user, err := s.invitedUser(ctx, token)
	if err != nil {
		return nil, err
	}
	passkey, err := s.finishRegistration(ctx, user, nil, domain.ChallengeInvitation, challengeID, name, response)
	if err != nil {
		return nil, err
	}
	if err := s.invitations.Redeem(ctx, hashToken(token), s.now(), passkey); err != nil {
		return nil, err
	}
	return s.getUser(ctx, user.ID) // The session version changed
}

// ListPasskeys returns the passkeys of a user.
func (s *PasskeyDomainService) ListPasskeys(ctx context.Context, userID string) ([]domain.Passkey, error) {
	return s.passkeys.ListByUserID(ctx, userID)
}

// BeginAddPasskey starts the creation of another passkey.
func (s *PasskeyDomainService) BeginAddPasskey(ctx context.Context, userID string) (*Ceremony, error) {
	user, passkeys, err := s.loadOwner(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(passkeys) >= maxPasskeysPerUser {
		return nil, fmt.Errorf("%w: too many passkeys", domain.ErrInvalidData)
	}
	options, session, err := s.verifier.BeginRegistration(user, passkeys)
	if err != nil {
		return nil, err
	}
	return s.startCeremony(ctx, domain.ChallengeAddPasskey, userID, options, session)
}

// FinishAddPasskey stores another passkey of the user.
func (s *PasskeyDomainService) FinishAddPasskey(ctx context.Context, userID, challengeID, name string, response []byte) (*domain.Passkey, error) {
	user, passkeys, err := s.loadOwner(ctx, userID)
	if err != nil {
		return nil, err
	}
	passkey, err := s.finishRegistration(ctx, user, passkeys, domain.ChallengeAddPasskey, challengeID, name, response)
	if err != nil {
		return nil, err
	}
	return passkey, s.passkeys.Create(ctx, passkey)
}

// DeletePasskey deletes a passkey of the user, unless it is the only one.
func (s *PasskeyDomainService) DeletePasskey(ctx context.Context, userID, id string) error {
	return s.passkeys.DeleteUnlessLast(ctx, userID, id)
}

func (s *PasskeyDomainService) startCeremony(ctx context.Context, purpose domain.ChallengePurpose, userID string, options json.RawMessage, session []byte) (*Ceremony, error) {
	challenge := &domain.AuthChallenge{Purpose: purpose, UserID: userID, Session: session, ExpiresAt: s.now().Add(challengeLifetime)}
	if err := s.challenges.Create(ctx, challenge); err != nil {
		return nil, err
	}
	return &Ceremony{ChallengeID: challenge.ID, Options: options}, nil
}

func (s *PasskeyDomainService) takeChallenge(ctx context.Context, id string, purpose domain.ChallengePurpose) (*domain.AuthChallenge, error) {
	challenge, err := s.challenges.Take(ctx, id, purpose, s.now())
	if err != nil {
		return nil, err
	}
	if challenge == nil {
		return nil, fmt.Errorf("%w: the challenge expired or was already used", domain.ErrInvalidPasskey)
	}
	return challenge, nil
}

func (s *PasskeyDomainService) finishRegistration(
	ctx context.Context, user *domain.User, existing []domain.Passkey,
	purpose domain.ChallengePurpose, challengeID, name string, response []byte,
) (*domain.Passkey, error) {
	if length := utf8.RuneCountInString(name); length == 0 || length > maxPasskeyNameLength {
		return nil, fmt.Errorf("%w: passkey name", domain.ErrInvalidData)
	}
	challenge, err := s.takeChallenge(ctx, challengeID, purpose)
	if err != nil {
		return nil, err
	}
	if challenge.UserID != user.ID {
		return nil, fmt.Errorf("%w: the challenge belongs to another user", domain.ErrInvalidPasskey)
	}
	passkey, err := s.verifier.FinishRegistration(user, existing, challenge.Session, response)
	if err != nil {
		return nil, err
	}
	passkey.Name = name
	return passkey, nil
}

func (s *PasskeyDomainService) invitedUser(ctx context.Context, token string) (*domain.User, error) {
	invitation, err := s.invitations.GetByTokenHash(ctx, hashToken(token), s.now())
	if err != nil {
		return nil, err
	}
	if invitation == nil {
		return nil, domain.ErrInvalidInvitation
	}
	user, err := s.getUser(ctx, invitation.UserID)
	if errors.Is(err, domain.ErrRecordNotFound) {
		return nil, domain.ErrInvalidInvitation
	}
	return user, err
}

func (s *PasskeyDomainService) loadOwner(ctx context.Context, userID string) (*domain.User, []domain.Passkey, error) {
	user, err := s.getUser(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	passkeys, err := s.passkeys.ListByUserID(ctx, userID)
	return user, passkeys, err
}

func (s *PasskeyDomainService) getUser(ctx context.Context, userID string) (*domain.User, error) {
	user, err := s.users.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, domain.ErrRecordNotFound
	}
	return user, nil
}

// hashToken needs no salt or slow hash: the tokens are random and 256 bits long.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
