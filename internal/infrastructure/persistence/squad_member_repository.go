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

// SquadMemberRepositoryImpl implements domain.SquadMemberRepository interface.
type SquadMemberRepositoryImpl struct {
	db     *gorm.DB
	mapper *persistence.SquadMemberPersistenceMapper
}

// NewSquadMemberRepository creates a new SquadMemberRepository implementation.
func NewSquadMemberRepository(db *gorm.DB) domain.SquadMemberRepository {
	return &SquadMemberRepositoryImpl{
		db:     db,
		mapper: persistence.NewSquadMemberPersistenceMapper(),
	}
}

// Create adds a player to the squad of a season
func (r *SquadMemberRepositoryImpl) Create(ctx context.Context, squadMember *domain.SquadMember) error {
	modelSquadMember := r.mapper.DomainToModel(squadMember)
	if err := r.db.WithContext(ctx).Create(modelSquadMember).Error; err != nil {
		return translateWriteError(err)
	}

	*squadMember = *r.mapper.ModelToDomain(modelSquadMember)
	return nil
}

// GetSquadMemberByID retrieves a place in a squad by its ID
func (r *SquadMemberRepositoryImpl) GetSquadMemberByID(ctx context.Context, id uint64) (*domain.SquadMember, error) {
	var squadMember model.SquadMember
	result := r.db.WithContext(ctx).
		Preload("Player").
		Preload("Season").
		First(&squadMember, id)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, fmt.Errorf("error getting squad member relationship by ID: %w", result.Error)
	}
	return r.mapper.ModelToDomain(&squadMember), nil
}

// GetPaginatedSquadMembers retrieves one page of the squads that pass the filter
func (r *SquadMemberRepositoryImpl) GetPaginatedSquadMembers(ctx context.Context, seasonID *uint64, sort string, order string, page int, pageSize int) ([]domain.SquadMember, int64, error) {
	query := whereOptional(r.db.WithContext(ctx), "season_id", seasonID)
	squadMembers, total, err := findPage[model.SquadMember](query, EntitySquadMember, sort, order, page, pageSize, "Player", "Season")
	return r.mapper.ModelListToDomain(squadMembers), total, err
}

// UpdateSquadMember changes the squad number, the only part of a squad place that can change
func (r *SquadMemberRepositoryImpl) UpdateSquadMember(ctx context.Context, squadMember *domain.SquadMember) error {
	err := r.db.WithContext(ctx).
		Model(&model.SquadMember{}).
		Where(whereID, squadMember.ID).
		Update("squad_number", squadMember.SquadNumber).Error
	return translateWriteError(err)
}

// DeleteSquadMember removes a player from a squad, unless the player has been in its matches
func (r *SquadMemberRepositoryImpl) DeleteSquadMember(ctx context.Context, id uint64) error {
	result := r.db.WithContext(ctx).
		Where(whereID, id).
		Where(`NOT EXISTS (SELECT 1 FROM match_players mp JOIN matches m ON m.id = mp.match_id
			WHERE mp.player_id = squad_members.player_id AND m.season_id = squad_members.season_id)`).
		Delete(&model.SquadMember{})
	if result.Error != nil {
		return fmt.Errorf("failed to delete squad member relationship: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return domain.ErrRecordInUse
	}
	return nil
}
