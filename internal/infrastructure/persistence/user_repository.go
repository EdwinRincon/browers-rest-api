package persistence

import (
	"context"
	"errors"
	"fmt"

	persistenceMapper "github.com/EdwinRincon/browersfc-api/adapter/persistence"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
	"gorm.io/gorm"
)

// UserRepositoryImpl implements the UserRepository interface using GORM.
type UserRepositoryImpl struct {
	db     *gorm.DB
	mapper *persistenceMapper.UserPersistenceMapper
}

// NewUserRepository creates a new UserRepository instance.
func NewUserRepository(db *gorm.DB) domain.UserRepository {
	return &UserRepositoryImpl{
		db:     db,
		mapper: persistenceMapper.NewUserPersistenceMapper(),
	}
}

func (ur *UserRepositoryImpl) GetUserByUsername(ctx context.Context, username string) (*domain.User, error) {
	var userModel model.User
	result := ur.db.WithContext(ctx).
		Preload("Role").
		Where("username = ?", username).
		First(&userModel)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, fmt.Errorf("error getting user by username: %w", result.Error)
	}

	return ur.mapper.ModelToDomain(&userModel), nil
}

// GetUserByID retrieves a user by their ID, preloading the Role.
func (ur *UserRepositoryImpl) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	var userModel model.User
	result := ur.db.WithContext(ctx).
		Preload("Role").
		Where(whereID, id).
		First(&userModel)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}

	return ur.mapper.ModelToDomain(&userModel), nil
}

// GetPaginatedUsers retrieves a paginated list of users with their roles and total count.
func (ur *UserRepositoryImpl) GetPaginatedUsers(ctx context.Context, sort string, order string, page int, pageSize int) ([]domain.User, int64, error) {
	var users []model.User
	var total int64

	// Count total records
	countQuery := ur.db.WithContext(ctx).Model(&model.User{})
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("error counting total users: %w", err)
	}

	// Build the data query with eager loading
	query := ur.db.WithContext(ctx).Model(&model.User{}).
		Preload("Role").
		Preload("Passkeys", func(db *gorm.DB) *gorm.DB { return db.Select("id", "user_id") })

	// Apply sorting (safe and validated)
	col, raw, err := BuildOrderClause(EntityUser, sort, order)
	if err != nil {
		return nil, 0, fmt.Errorf("error building sort clause: %w", err)
	}

	if raw != "" {
		query = query.Order(raw)
	} else {
		query = query.Order(col)
	}

	// Apply pagination
	offset := page * pageSize
	query = query.Offset(offset).Limit(pageSize)

	// Execute the query
	if err := query.Find(&users).Error; err != nil {
		return nil, 0, fmt.Errorf("error fetching users: %w", err)
	}

	return ur.mapper.ModelListToDomain(users), total, nil
}

func (ur *UserRepositoryImpl) CreateUser(ctx context.Context, user *domain.User) error {
	userModel := ur.mapper.DomainToModel(user)
	if err := ur.db.WithContext(ctx).Create(userModel).Error; err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	*user = *ur.mapper.ModelToDomain(userModel)
	return nil
}

func (ur *UserRepositoryImpl) UpdateUser(ctx context.Context, id string, user *domain.User) error {
	userModel := ur.mapper.DomainToModel(user)
	return ur.db.WithContext(ctx).
		Model(&model.User{}).
		Where(whereID, id).
		Select("*").
		Omit("id", "created_at", "session_version"). // only RevokeSessions changes the version
		Updates(userModel).Error
}

// DeleteUser deletes the user with everything that gives access to the account.
func (ur *UserRepositoryImpl) DeleteUser(ctx context.Context, id string) error {
	return ur.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, access := range []any{&model.Passkey{}, &model.Invitation{}, &model.AuthChallenge{}} {
			if err := tx.Where(whereUserID, id).Delete(access).Error; err != nil {
				return fmt.Errorf("failed to delete user access: %w", err)
			}
		}
		return tx.Delete(&model.User{}, whereID, id).Error
	})
}

// CountOtherActiveAdmins counts the administrators with a passkey, except the given user.
func (ur *UserRepositoryImpl) CountOtherActiveAdmins(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := ur.db.WithContext(ctx).Model(&model.User{}).
		Joins("JOIN roles ON roles.id = users.role_id").
		Where("roles.name = ? AND users.id <> ?", domain.RoleAdmin, userID).
		Where("EXISTS (SELECT 1 FROM passkeys WHERE passkeys.user_id = users.id)").
		Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("failed to count administrators: %w", err)
	}
	return count, nil
}

// RevokeSessions increments the session version, which existing tokens no longer match.
func (ur *UserRepositoryImpl) RevokeSessions(ctx context.Context, id string) error {
	err := ur.db.WithContext(ctx).
		Model(&model.User{}).
		Where(whereID, id).
		Update("session_version", gorm.Expr("session_version + 1")).Error
	if err != nil {
		return fmt.Errorf("failed to revoke sessions: %w", err)
	}
	return nil
}
