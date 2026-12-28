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

type PlayerRepositoryImpl struct {
	db     *gorm.DB
	mapper *persistence.PlayerPersistenceMapper
}

func NewPlayerRepository(db *gorm.DB) domain.PlayerRepository {
	return &PlayerRepositoryImpl{
		db:     db,
		mapper: persistence.NewPlayerPersistenceMapper(),
	}
}

func (pr *PlayerRepositoryImpl) GetPlayerByNickName(ctx context.Context, nickName string) (*domain.Player, error) {
	var player model.Player
	result := pr.db.WithContext(ctx).
		Where("nick_name = ?", nickName).
		First(&player)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, fmt.Errorf("error getting player by nickname: %w", result.Error)
	}
	return pr.mapper.ModelToDomain(&player), nil
}

// GetPlayerByID retrieves a player by their ID.
func (pr *PlayerRepositoryImpl) GetPlayerByID(ctx context.Context, id uint64) (*domain.Player, error) {
	var player model.Player
	result := pr.db.WithContext(ctx).
		Where(whereID, id).
		First(&player)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return pr.mapper.ModelToDomain(&player), nil
}

// GetPaginatedPlayers retrieves a paginated list of players and the total count.
func (pr *PlayerRepositoryImpl) GetPaginatedPlayers(ctx context.Context, sort string, order string, page int, pageSize int) ([]domain.Player, int64, error) {
	players, total, err := findPage[model.Player](pr.db.WithContext(ctx), EntityPlayer, sort, order, page, pageSize)
	return pr.mapper.ModelListToDomain(players), total, err
}

func (pr *PlayerRepositoryImpl) CreatePlayer(ctx context.Context, player *domain.Player) error {
	modelPlayer := pr.mapper.DomainToModel(player)
	if err := pr.db.WithContext(ctx).Create(modelPlayer).Error; err != nil {
		return translateWriteError(err)
	}

	*player = *pr.mapper.ModelToDomain(modelPlayer)
	return nil
}

func (pr *PlayerRepositoryImpl) UpdatePlayer(ctx context.Context, id uint64, player *domain.Player) error {
	modelPlayer := pr.mapper.DomainToModel(player)
	err := pr.db.WithContext(ctx).
		Model(&model.Player{}).
		Where(whereID, id).
		Select("*").
		Updates(modelPlayer).Error
	return translateWriteError(err)
}

func (pr *PlayerRepositoryImpl) DeletePlayer(ctx context.Context, id uint64) error {
	return translateDeleteError(pr.db.WithContext(ctx).Delete(&model.Player{}, id).Error)
}
