package service

import (
	"context"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// StatisticsDomainService answers with what is calculated from the matches.
type StatisticsDomainService struct {
	statisticsRepository domain.StatisticsRepository
	seasonRepository     domain.SeasonRepository
	teamRepository       domain.TeamRepository
}

func NewStatisticsDomainService(
	statisticsRepository domain.StatisticsRepository,
	seasonRepository domain.SeasonRepository,
	teamRepository domain.TeamRepository,
) *StatisticsDomainService {
	return &StatisticsDomainService{
		statisticsRepository: statisticsRepository,
		seasonRepository:     seasonRepository,
		teamRepository:       teamRepository,
	}
}

// GetStandings retrieves the table of a season.
func (s *StatisticsDomainService) GetStandings(ctx context.Context, seasonID uint64) ([]domain.Standing, error) {
	if err := s.requireSeason(ctx, seasonID); err != nil {
		return nil, err
	}
	return s.statisticsRepository.GetStandings(ctx, seasonID)
}

// GetPlayerStats retrieves the totals of the players in a season.
func (s *StatisticsDomainService) GetPlayerStats(ctx context.Context, filter domain.PlayerStatsFilter, sort string, order string, page int, pageSize int) ([]domain.PlayerSeasonStats, int64, error) {
	if err := s.requireSeason(ctx, filter.SeasonID); err != nil {
		return nil, 0, err
	}
	return s.statisticsRepository.GetPlayerStats(ctx, filter, sort, order, page, pageSize)
}

// GetPlayerCareer retrieves the totals of a player in every season.
func (s *StatisticsDomainService) GetPlayerCareer(ctx context.Context, playerID uint64) (*domain.PlayerCareer, error) {
	return s.statisticsRepository.GetPlayerCareer(ctx, playerID)
}

// GetClubSquad retrieves the players of the club in the current season. There are none until
// an administrator chooses the club and the current season.
func (s *StatisticsDomainService) GetClubSquad(ctx context.Context) ([]domain.PlayerSeasonStats, error) {
	club, err := s.teamRepository.GetClub(ctx)
	if err != nil || club == nil {
		return nil, err
	}
	season, err := s.seasonRepository.GetCurrentSeason(ctx)
	if err != nil || season == nil {
		return nil, err
	}

	filter := domain.PlayerStatsFilter{SeasonID: season.ID, TeamID: &club.ID}
	squad, _, err := s.statisticsRepository.GetPlayerStats(ctx, filter, "squad_number", "asc", 0, maxSquadSize)
	return squad, err
}

func (s *StatisticsDomainService) requireSeason(ctx context.Context, id uint64) error {
	season, err := s.seasonRepository.GetSeasonByID(ctx, id)
	if err != nil {
		return err
	}
	if season == nil {
		return domain.ErrSeasonNotFound
	}
	return nil
}
