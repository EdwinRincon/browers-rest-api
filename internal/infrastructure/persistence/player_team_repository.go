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

// PlayerTeamRepositoryImpl implements domain.PlayerTeamRepository interface.
type PlayerTeamRepositoryImpl struct {
	db     *gorm.DB
	mapper *persistence.PlayerTeamPersistenceMapper
}

// NewPlayerTeamRepository creates a new PlayerTeamRepository implementation.
func NewPlayerTeamRepository(db *gorm.DB) domain.PlayerTeamRepository {
	return &PlayerTeamRepositoryImpl{
		db:     db,
		mapper: persistence.NewPlayerTeamPersistenceMapper(),
	}
}

// Create adds a player to the squad of a team in a season
func (r *PlayerTeamRepositoryImpl) Create(ctx context.Context, playerTeam *domain.PlayerTeam) error {
	modelPlayerTeam := r.mapper.DomainToModel(playerTeam)
	if err := r.db.WithContext(ctx).Create(modelPlayerTeam).Error; err != nil {
		return translateWriteError(err)
	}

	*playerTeam = *r.mapper.ModelToDomain(modelPlayerTeam)
	return nil
}

// GetPlayerTeamByID retrieves a place in a squad by its ID
func (r *PlayerTeamRepositoryImpl) GetPlayerTeamByID(ctx context.Context, id uint64) (*domain.PlayerTeam, error) {
	var playerTeam model.PlayerTeam
	result := r.db.WithContext(ctx).
		Preload("Player").
		Preload("Team").
		Preload("Season").
		First(&playerTeam, id)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, fmt.Errorf("error getting player team relationship by ID: %w", result.Error)
	}
	return r.mapper.ModelToDomain(&playerTeam), nil
}

// GetPaginatedPlayerTeams retrieves one page of the squads that pass the filter
func (r *PlayerTeamRepositoryImpl) GetPaginatedPlayerTeams(ctx context.Context, filter domain.PlayerTeamFilter, sort string, order string, page int, pageSize int) ([]domain.PlayerTeam, int64, error) {
	query := whereOptional(r.db.WithContext(ctx), "season_id", filter.SeasonID)
	query = whereOptional(query, "team_id", filter.TeamID)
	playerTeams, total, err := findPage[model.PlayerTeam](query, EntityPlayerTeam, sort, order, page, pageSize, "Player", "Team", "Season")
	return r.mapper.ModelListToDomain(playerTeams), total, err
}

// UpdatePlayerTeam changes the squad number, the only part of a squad place that can change
func (r *PlayerTeamRepositoryImpl) UpdatePlayerTeam(ctx context.Context, playerTeam *domain.PlayerTeam) error {
	err := r.db.WithContext(ctx).
		Model(&model.PlayerTeam{}).
		Where(whereID, playerTeam.ID).
		Update("squad_number", playerTeam.SquadNumber).Error
	return translateWriteError(err)
}

// DeletePlayerTeam removes a player from a squad, unless the player has been in its matches
func (r *PlayerTeamRepositoryImpl) DeletePlayerTeam(ctx context.Context, id uint64) error {
	result := r.db.WithContext(ctx).
		Where(whereID, id).
		Where(`NOT EXISTS (SELECT 1 FROM match_players mp JOIN matches m ON m.id = mp.match_id
			WHERE mp.player_id = player_teams.player_id AND mp.team_id = player_teams.team_id AND m.season_id = player_teams.season_id)`).
		Delete(&model.PlayerTeam{})
	if result.Error != nil {
		return fmt.Errorf("failed to delete player team relationship: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return domain.ErrRecordInUse
	}
	return nil
}
