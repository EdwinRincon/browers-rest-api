package service

import (
	"context"
	"fmt"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// PlayerStatsDomainService implements business logic for PlayerStat operations.
// It contains domain rules and validation while being infrastructure-agnostic.
type PlayerStatsDomainService struct {
	playerStatsRepository domain.PlayerStatsRepository
	playerRepository      domain.PlayerRepository
	matchRepository       domain.MatchRepository
	seasonRepository      domain.SeasonRepository
	teamRepository        domain.TeamRepository
}

func NewPlayerStatsDomainService(
	playerStatsRepository domain.PlayerStatsRepository,
	playerRepository domain.PlayerRepository,
	matchRepository domain.MatchRepository,
	seasonRepository domain.SeasonRepository,
	teamRepository domain.TeamRepository,
) *PlayerStatsDomainService {
	return &PlayerStatsDomainService{
		playerStatsRepository: playerStatsRepository,
		playerRepository:      playerRepository,
		matchRepository:       matchRepository,
		seasonRepository:      seasonRepository,
		teamRepository:        teamRepository,
	}
}

func (s *PlayerStatsDomainService) CreatePlayerStat(ctx context.Context, playerStat *domain.PlayerStat) error {
	// Validate domain rules
	if !playerStat.IsValid() {
		return domain.ErrInvalidData
	}

	// Validate Player exists
	player, err := s.playerRepository.GetPlayerByID(ctx, playerStat.PlayerID)
	if err != nil {
		return fmt.Errorf("failed to check player: %w", err)
	}
	if player == nil {
		return domain.ErrPlayerNotFound
	}

	// Validate Match exists
	match, err := s.matchRepository.GetMatchByID(ctx, playerStat.MatchID)
	if err != nil {
		return fmt.Errorf("failed to check match: %w", err)
	}
	if match == nil {
		return domain.ErrRecordNotFound
	}

	// Validate Season exists
	season, err := s.seasonRepository.GetSeasonByID(ctx, playerStat.SeasonID)
	if err != nil {
		return fmt.Errorf("failed to check season: %w", err)
	}
	if season == nil {
		return domain.ErrSeasonNotFound
	}

	// Validate Team exists if provided
	if playerStat.TeamID != nil {
		team, err := s.teamRepository.GetTeamByID(ctx, *playerStat.TeamID)
		if err != nil {
			return fmt.Errorf("failed to check team: %w", err)
		}
		if team == nil {
			return domain.ErrTeamNotFound
		}
	}

	return s.playerStatsRepository.CreatePlayerStat(ctx, playerStat)
}

func (s *PlayerStatsDomainService) GetPlayerStatByID(ctx context.Context, id uint64) (*domain.PlayerStat, error) {
	if id == 0 {
		return nil, domain.ErrInvalidData
	}

	playerStat, err := s.playerStatsRepository.GetPlayerStatByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get player stat by ID: %w", err)
	}
	if playerStat == nil {
		return nil, domain.ErrRecordNotFound
	}

	return playerStat, nil
}

func (s *PlayerStatsDomainService) GetPlayerStatsByPlayerID(ctx context.Context, playerID uint64) ([]domain.PlayerStat, error) {
	if playerID == 0 {
		return nil, domain.ErrInvalidData
	}

	// Check if player exists
	player, err := s.playerRepository.GetPlayerByID(ctx, playerID)
	if err != nil {
		return nil, fmt.Errorf("failed to check player: %w", err)
	}
	if player == nil {
		return nil, domain.ErrPlayerNotFound
	}

	return s.playerStatsRepository.GetPlayerStatsByPlayerID(ctx, playerID)
}

func (s *PlayerStatsDomainService) GetPlayerStatsByMatchID(ctx context.Context, matchID uint64) ([]domain.PlayerStat, error) {
	if matchID == 0 {
		return nil, domain.ErrInvalidData
	}

	// Check if match exists
	match, err := s.matchRepository.GetMatchByID(ctx, matchID)
	if err != nil {
		return nil, fmt.Errorf("failed to check match: %w", err)
	}
	if match == nil {
		return nil, domain.ErrRecordNotFound
	}

	return s.playerStatsRepository.GetPlayerStatsByMatchID(ctx, matchID)
}

func (s *PlayerStatsDomainService) GetPlayerStatsBySeasonID(ctx context.Context, seasonID uint64) ([]domain.PlayerStat, error) {
	if seasonID == 0 {
		return nil, domain.ErrInvalidData
	}

	// Check if season exists
	season, err := s.seasonRepository.GetSeasonByID(ctx, seasonID)
	if err != nil {
		return nil, fmt.Errorf("failed to check season: %w", err)
	}
	if season == nil {
		return nil, domain.ErrSeasonNotFound
	}

	return s.playerStatsRepository.GetPlayerStatsBySeasonID(ctx, seasonID)
}

func (s *PlayerStatsDomainService) GetPaginatedPlayerStats(ctx context.Context, sort string, order string, page int, pageSize int) ([]domain.PlayerStat, int64, error) {
	return s.playerStatsRepository.GetPaginatedPlayerStats(ctx, sort, order, page, pageSize)
}

// UpdatePlayerStat replaces a player stat with the given complete entity.
func (s *PlayerStatsDomainService) UpdatePlayerStat(ctx context.Context, id uint64, playerStat *domain.PlayerStat) (*domain.PlayerStat, error) {
	// Get existing player stat
	existingPlayerStat, err := s.playerStatsRepository.GetPlayerStatByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get player stat by ID: %w", err)
	}
	if existingPlayerStat == nil {
		return nil, domain.ErrRecordNotFound
	}

	// Validate Team exists if it is being changed
	teamChanged := playerStat.TeamID != nil &&
		(existingPlayerStat.TeamID == nil || *playerStat.TeamID != *existingPlayerStat.TeamID)
	if teamChanged {
		team, err := s.teamRepository.GetTeamByID(ctx, *playerStat.TeamID)
		if err != nil {
			return nil, fmt.Errorf("failed to check team: %w", err)
		}
		if team == nil {
			return nil, domain.ErrTeamNotFound
		}
	}

	if !playerStat.IsValid() {
		return nil, domain.ErrInvalidData
	}

	if err := s.playerStatsRepository.UpdatePlayerStat(ctx, id, playerStat); err != nil {
		return nil, fmt.Errorf("failed to update player stat: %w", err)
	}

	return playerStat, nil
}

func (s *PlayerStatsDomainService) DeletePlayerStat(ctx context.Context, id uint64) error {
	if id == 0 {
		return domain.ErrInvalidData
	}

	// Check if player stat exists
	existingPlayerStat, err := s.playerStatsRepository.GetPlayerStatByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get player stat by ID: %w", err)
	}
	if existingPlayerStat == nil {
		return domain.ErrRecordNotFound
	}

	return s.playerStatsRepository.DeletePlayerStat(ctx, id)
}
