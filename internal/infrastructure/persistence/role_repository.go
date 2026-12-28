package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/EdwinRincon/browersfc-api/adapter/persistence"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
	"gorm.io/gorm"
)

type RoleRepositoryImpl struct {
	db     *gorm.DB
	mapper *persistence.RolePersistenceMapper
}

func NewRoleRepository(db *gorm.DB) domain.RoleRepository {
	return &RoleRepositoryImpl{
		db:     db,
		mapper: persistence.NewRolePersistenceMapper(),
	}
}

func (rr *RoleRepositoryImpl) GetRoleByName(ctx context.Context, name string) (*domain.Role, error) {
	var roleModel model.Role
	err := rr.db.WithContext(ctx).
		Where("name = ?", name).
		First(&roleModel).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return rr.mapper.ModelToDomain(&roleModel), nil
}

func (rr *RoleRepositoryImpl) GetRoleByID(ctx context.Context, id uint64) (*domain.Role, error) {
	var roleModel model.Role
	result := rr.db.WithContext(ctx).Where("id = ?", id).First(&roleModel)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return rr.mapper.ModelToDomain(&roleModel), nil
}

func (rr *RoleRepositoryImpl) GetPaginatedRoles(ctx context.Context, sort string, order string, page int, pageSize int) ([]domain.Role, int64, error) {
	var roleModels []model.Role
	var total int64

	countQuery := rr.db.WithContext(ctx).Model(&model.Role{})
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	dataQuery := rr.db.WithContext(ctx).Model(&model.Role{})

	// Apply sorting (safe and validated)
	col, raw, err := BuildOrderClause(EntityRole, sort, order)
	if err != nil {
		return nil, 0, fmt.Errorf("error building sort clause: %w", err)
	}

	if raw != "" {
		dataQuery = dataQuery.Order(raw)
	} else {
		dataQuery = dataQuery.Order(col)
	}

	offset := page * pageSize
	if err := dataQuery.Offset(offset).Limit(pageSize).Find(&roleModels).Error; err != nil {
		return nil, 0, err
	}

	// Convert to domain entities
	domainRoles := make([]domain.Role, len(roleModels))
	for i, roleModel := range roleModels {
		domainRole := rr.mapper.ModelToDomain(&roleModel)
		domainRoles[i] = *domainRole
	}

	return domainRoles, total, nil
}
