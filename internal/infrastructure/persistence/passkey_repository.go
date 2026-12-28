package persistence

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const whereUserID = "user_id = ?"

// maxPendingLogins is far above what the club needs in the few minutes that a login lasts.
const maxPendingLogins = 1000

// PasskeyRepository implements domain.PasskeyRepository using GORM.
type PasskeyRepository struct {
	db *gorm.DB
}

// NewPasskeyRepository creates a new PasskeyRepository instance.
func NewPasskeyRepository(db *gorm.DB) domain.PasskeyRepository {
	return &PasskeyRepository{db: db}
}

// ListByUserID returns the passkeys of a user, oldest first.
func (r *PasskeyRepository) ListByUserID(ctx context.Context, userID string) ([]domain.Passkey, error) {
	var models []model.Passkey
	if err := r.db.WithContext(ctx).Where(whereUserID, userID).Order("created_at, id").Find(&models).Error; err != nil {
		return nil, fmt.Errorf("list passkeys: %w", err)
	}
	passkeys := make([]domain.Passkey, len(models))
	for i, m := range models {
		passkeys[i] = domain.Passkey(m)
	}
	return passkeys, nil
}

// Create stores a new passkey and sets its ID and creation time.
func (r *PasskeyRepository) Create(ctx context.Context, passkey *domain.Passkey) error {
	return createPasskey(r.db.WithContext(ctx), passkey)
}

func createPasskey(db *gorm.DB, passkey *domain.Passkey) error {
	passkeyModel := model.Passkey(*passkey)
	passkeyModel.ID = uuid.NewString()
	if err := db.Create(&passkeyModel).Error; err != nil {
		if pgErrorCode(err) == uniqueViolation {
			return domain.ErrRecordAlreadyExists
		}
		return fmt.Errorf("create passkey: %w", err)
	}
	*passkey = domain.Passkey(passkeyModel)
	return nil
}

// RecordUse saves the credential record that the latest login returned.
func (r *PasskeyRepository) RecordUse(ctx context.Context, credentialID, record []byte, usedAt time.Time) error {
	err := r.db.WithContext(ctx).Model(&model.Passkey{}).
		Where("credential_id = ?", credentialID).
		Updates(map[string]any{"record": record, "last_used_at": usedAt}).Error
	if err != nil {
		return fmt.Errorf("record passkey use: %w", err)
	}
	return nil
}

// DeleteUnlessLast deletes a passkey of the user if they have another one.
func (r *PasskeyRepository) DeleteUnlessLast(ctx context.Context, userID, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// The lock makes concurrent deletions wait, so they cannot remove every passkey
		var ids []string
		if err := tx.Model(&model.Passkey{}).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(whereUserID, userID).Order("id").Pluck("id", &ids).Error; err != nil {
			return fmt.Errorf("lock passkeys: %w", err)
		}
		result := tx.Where("user_id = ? AND id = ?", userID, id).Delete(&model.Passkey{})
		if result.Error != nil {
			return fmt.Errorf("delete passkey: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return domain.ErrRecordNotFound
		}

		var remaining int64
		if err := tx.Model(&model.Passkey{}).Where(whereUserID, userID).Count(&remaining).Error; err != nil {
			return fmt.Errorf("count passkeys: %w", err)
		}
		if remaining == 0 {
			return domain.ErrLastPasskey // Rolls the deletion back
		}
		return nil
	})
}

// InvitationRepository implements domain.InvitationRepository using GORM.
type InvitationRepository struct {
	db *gorm.DB
}

// NewInvitationRepository creates a new InvitationRepository instance.
func NewInvitationRepository(db *gorm.DB) domain.InvitationRepository {
	return &InvitationRepository{db: db}
}

// Replace stores the invitation and cancels the previous one of the same user.
func (r *InvitationRepository) Replace(ctx context.Context, invitation *domain.Invitation) error {
	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		UpdateAll: true,
	}).Create(&model.Invitation{
		UserID: invitation.UserID, TokenHash: invitation.TokenHash, ExpiresAt: invitation.ExpiresAt,
	}).Error
	if err != nil {
		return fmt.Errorf("store invitation: %w", err)
	}
	return nil
}

// GetByTokenHash returns the unexpired invitation with the hash, or nil.
func (r *InvitationRepository) GetByTokenHash(ctx context.Context, tokenHash string, now time.Time) (*domain.Invitation, error) {
	var invitation model.Invitation
	err := r.db.WithContext(ctx).Where("token_hash = ? AND expires_at > ?", tokenHash, now).First(&invitation).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get invitation: %w", err)
	}
	return &domain.Invitation{UserID: invitation.UserID, TokenHash: invitation.TokenHash, ExpiresAt: invitation.ExpiresAt}, nil
}

// Redeem consumes the invitation and leaves the passkey as the only access of its user.
func (r *InvitationRepository) Redeem(ctx context.Context, tokenHash string, now time.Time, passkey *domain.Passkey) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Deleting first makes a concurrent use of the same invitation find nothing
		result := tx.Where("token_hash = ? AND user_id = ? AND expires_at > ?", tokenHash, passkey.UserID, now).
			Delete(&model.Invitation{})
		if result.Error != nil {
			return fmt.Errorf("consume invitation: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return domain.ErrInvalidInvitation
		}

		if err := tx.Where(whereUserID, passkey.UserID).Delete(&model.Passkey{}).Error; err != nil {
			return fmt.Errorf("delete previous passkeys: %w", err)
		}
		if err := createPasskey(tx, passkey); err != nil {
			return err
		}
		return NewUserRepository(tx).RevokeSessions(ctx, passkey.UserID)
	})
}

// AuthChallengeRepository implements domain.AuthChallengeRepository using GORM.
type AuthChallengeRepository struct {
	db *gorm.DB
}

// NewAuthChallengeRepository creates a new AuthChallengeRepository instance.
func NewAuthChallengeRepository(db *gorm.DB) domain.AuthChallengeRepository {
	return &AuthChallengeRepository{db: db}
}

// Create stores a challenge. It also deletes the expired ones, so the table stays small.
func (r *AuthChallengeRepository) Create(ctx context.Context, challenge *domain.AuthChallenge) error {
	db := r.db.WithContext(ctx)
	if err := db.Where("expires_at <= ?", time.Now()).Delete(&model.AuthChallenge{}).Error; err != nil {
		return fmt.Errorf("delete expired challenges: %w", err)
	}

	challenge.ID = uuid.NewString()
	err := db.Create(&model.AuthChallenge{
		ID: challenge.ID, Purpose: string(challenge.Purpose), UserID: challenge.UserID,
		Session: challenge.Session, ExpiresAt: challenge.ExpiresAt,
	}).Error
	if err != nil {
		return fmt.Errorf("store challenge: %w", err)
	}
	if challenge.UserID == "" {
		return deleteOldestLogins(db)
	}
	return nil
}

// deleteOldestLogins keeps the logins that anyone can start, without an account, from filling
// the database. The operations of known users are never deleted.
func deleteOldestLogins(db *gorm.DB) error {
	const noUser = "user_id = ''"
	excess := db.Model(&model.AuthChallenge{}).Select("id").Where(noUser).Order("expires_at DESC, id").Offset(maxPendingLogins)
	if err := db.Where(noUser).Where("id IN (?)", excess).Delete(&model.AuthChallenge{}).Error; err != nil {
		return fmt.Errorf("delete the oldest logins: %w", err)
	}
	return nil
}

// Take returns the challenge and deletes it in one statement, so only one request can use it.
func (r *AuthChallengeRepository) Take(ctx context.Context, id string, purpose domain.ChallengePurpose, now time.Time) (*domain.AuthChallenge, error) {
	var taken []model.AuthChallenge
	err := r.db.WithContext(ctx).Clauses(clause.Returning{}).
		Where("id = ? AND purpose = ? AND expires_at > ?", id, string(purpose), now).
		Delete(&taken).Error
	if err != nil {
		return nil, fmt.Errorf("take challenge: %w", err)
	}
	if len(taken) == 0 {
		return nil, nil
	}
	return &domain.AuthChallenge{
		ID: taken[0].ID, Purpose: purpose, UserID: taken[0].UserID,
		Session: taken[0].Session, ExpiresAt: taken[0].ExpiresAt,
	}, nil
}
