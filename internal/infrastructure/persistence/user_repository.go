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
		Preload("Role")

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

func (ur *UserRepositoryImpl) DeleteUser(ctx context.Context, id string) error {
	return ur.db.WithContext(ctx).Delete(&model.User{}, whereID, id).Error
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
