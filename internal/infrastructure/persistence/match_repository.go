package persistence

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/EdwinRincon/browersfc-api/adapter/persistence"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
	"gorm.io/gorm"
)

type MatchRepositoryImpl struct {
	db           *gorm.DB
	mapper       *persistence.MatchPersistenceMapper
	playerMapper *persistence.MatchPlayerPersistenceMapper
}

func NewMatchRepository(db *gorm.DB) domain.MatchRepository {
	return &MatchRepositoryImpl{
		db:           db,
		mapper:       persistence.NewMatchPersistenceMapper(),
		playerMapper: persistence.NewMatchPlayerPersistenceMapper(),
	}
}

func (mr *MatchRepositoryImpl) CreateMatch(ctx context.Context, match *domain.Match) error {
	modelMatch := mr.mapper.DomainToModel(match)
	if err := mr.db.WithContext(ctx).Create(modelMatch).Error; err != nil {
		return translateWriteError(err)
	}

	*match = *mr.mapper.ModelToDomain(modelMatch)
	return nil
}

// GetMatchByID retrieves a match by its ID with basic preloads
func (mr *MatchRepositoryImpl) GetMatchByID(ctx context.Context, id uint64) (*domain.Match, error) {
	var match model.Match
	result := mr.db.WithContext(ctx).
		Preload("Season").
		Preload("HomeTeam").
		Preload("AwayTeam").
		Preload("MVPPlayer").
		Where(whereID, id).
		First(&match)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, fmt.Errorf("error getting match by ID: %w", result.Error)
	}
	return mr.mapper.ModelToDomain(&match), nil
}

// GetPaginatedMatches retrieves one page of the matches that pass the filter
func (mr *MatchRepositoryImpl) GetPaginatedMatches(ctx context.Context, filter domain.MatchFilter, sort string, order string, page int, pageSize int) ([]domain.Match, int64, error) {
	query := whereOptional(mr.db.WithContext(ctx), "season_id", filter.SeasonID)
	if filter.TeamID != nil {
		query = query.Where("? IN (home_team_id, away_team_id)", *filter.TeamID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	matches, total, err := findPage[model.Match](query, EntityMatch, sort, order, page, pageSize, "Season", "HomeTeam", "AwayTeam", "MVPPlayer")
	return mr.mapper.ModelListToDomain(matches), total, err
}

// GetNextMatchByTeamID retrieves the next scheduled match for a team
func (mr *MatchRepositoryImpl) GetNextMatchByTeamID(ctx context.Context, teamID uint64) (*domain.Match, error) {
	var match model.Match
	result := mr.db.WithContext(ctx).
		Preload("HomeTeam").
		Preload("AwayTeam").
		Preload("Season").
		Where("(home_team_id = ? OR away_team_id = ?)", teamID, teamID).
		Where("kickoff >= ?", time.Now()).
		Where("status = ?", "scheduled").
		Order("kickoff ASC").
		First(&match)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, fmt.Errorf("error getting next match for team: %w", result.Error)
	}
	return mr.mapper.ModelToDomain(&match), nil
}

// UpdateMatch updates an existing match, except its MVP
func (mr *MatchRepositoryImpl) UpdateMatch(ctx context.Context, id uint64, match *domain.Match) error {
	err := mr.db.WithContext(ctx).
		Model(&model.Match{}).
		Where(whereID, id).
		Select("*").
		Omit("id", "created_at", "mvp_player_id").
		Updates(mr.mapper.DomainToModel(match)).Error
	return translateWriteError(err)
}

func (mr *MatchRepositoryImpl) DeleteMatch(ctx context.Context, id uint64) error {
	return mr.db.WithContext(ctx).Delete(&model.Match{}, id).Error
}

// GetMatchPlayers retrieves the players of a match: the starters first
func (mr *MatchRepositoryImpl) GetMatchPlayers(ctx context.Context, matchID uint64) ([]domain.MatchPlayer, error) {
	var rows []model.MatchPlayer
	err := mr.db.WithContext(ctx).
		Preload("Player").
		Where("match_id = ?", matchID).
		Order("team_id, starting DESC, player_id").
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("error getting the players of a match: %w", err)
	}

	players := make([]domain.MatchPlayer, len(rows))
	for i := range rows {
		players[i] = *mr.playerMapper.ModelToDomain(&rows[i])
	}
	return players, nil
}

// SaveMatchPlayers replaces the players and the MVP of a match in one transaction
func (mr *MatchRepositoryImpl) SaveMatchPlayers(ctx context.Context, matchID uint64, players []domain.MatchPlayer, mvpPlayerID *uint64) error {
	rows := make([]*model.MatchPlayer, len(players))
	for i := range players {
		rows[i] = mr.playerMapper.DomainToModel(&players[i])
		rows[i].MatchID = matchID
	}

	err := mr.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// This update goes first because it locks the match, so that two saves do not mix
		err := tx.Model(&model.Match{}).Where(whereID, matchID).Update("mvp_player_id", mvpPlayerID).Error
		if err != nil {
			return err
		}
		if err := tx.Where("match_id = ?", matchID).Delete(&model.MatchPlayer{}).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		return tx.Create(rows).Error
	})
	return translateWriteError(err)
}
