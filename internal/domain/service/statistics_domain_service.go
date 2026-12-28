package service

import (
	"context"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// StatisticsDomainService answers with what is calculated from the matches.
type StatisticsDomainService struct {
	statisticsRepository domain.StatisticsRepository
	seasonRepository     domain.SeasonRepository
}

func NewStatisticsDomainService(
	statisticsRepository domain.StatisticsRepository,
	seasonRepository domain.SeasonRepository,
) *StatisticsDomainService {
	return &StatisticsDomainService{
		statisticsRepository: statisticsRepository,
		seasonRepository:     seasonRepository,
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
func (s *StatisticsDomainService) GetPlayerStats(ctx context.Context, seasonID uint64, sort string, order string, page int, pageSize int) ([]domain.PlayerSeasonStats, int64, error) {
	if err := s.requireSeason(ctx, seasonID); err != nil {
		return nil, 0, err
	}
	return s.statisticsRepository.GetPlayerStats(ctx, seasonID, sort, order, page, pageSize)
}

// GetPlayerCareer retrieves the totals of a player in every season.
func (s *StatisticsDomainService) GetPlayerCareer(ctx context.Context, playerID uint64) (*domain.PlayerCareer, error) {
	return s.statisticsRepository.GetPlayerCareer(ctx, playerID)
}

// GetClubSquad retrieves the squad of the current season. It is empty until an administrator
// chooses the current season.
func (s *StatisticsDomainService) GetClubSquad(ctx context.Context) ([]domain.PlayerSeasonStats, error) {
	season, err := s.seasonRepository.GetCurrentSeason(ctx)
	if err != nil || season == nil {
		return nil, err
	}
	squad, _, err := s.statisticsRepository.GetPlayerStats(ctx, season.ID, "squad_number", "asc", 0, maxSquadSize)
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
