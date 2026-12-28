package service

import (
	"context"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// PlayerTeamDomainService implements business logic for the squads: the players that each
// team has in each season.
type PlayerTeamDomainService struct {
	playerTeamRepository domain.PlayerTeamRepository
}

func NewPlayerTeamDomainService(playerTeamRepository domain.PlayerTeamRepository) *PlayerTeamDomainService {
	return &PlayerTeamDomainService{playerTeamRepository: playerTeamRepository}
}

// CreatePlayerTeam adds a player to a squad. It returns ErrInvalidData when the player, the
// team or the season do not exist.
func (s *PlayerTeamDomainService) CreatePlayerTeam(ctx context.Context, playerTeam *domain.PlayerTeam) (*domain.PlayerTeam, error) {
	if !playerTeam.IsValid() {
		return nil, domain.ErrInvalidData
	}
	if err := s.playerTeamRepository.Create(ctx, playerTeam); err != nil {
		return nil, err
	}
	return s.GetPlayerTeamByID(ctx, playerTeam.ID)
}

func (s *PlayerTeamDomainService) GetPlayerTeamByID(ctx context.Context, id uint64) (*domain.PlayerTeam, error) {
	playerTeam, err := s.playerTeamRepository.GetPlayerTeamByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if playerTeam == nil {
		return nil, domain.ErrRecordNotFound
	}
	return playerTeam, nil
}

func (s *PlayerTeamDomainService) GetPaginatedPlayerTeams(ctx context.Context, filter domain.PlayerTeamFilter, sort string, order string, page int, pageSize int) ([]domain.PlayerTeam, int64, error) {
	return s.playerTeamRepository.GetPaginatedPlayerTeams(ctx, filter, sort, order, page, pageSize)
}

// UpdateSquadNumber changes or removes the number of a player in a squad.
func (s *PlayerTeamDomainService) UpdateSquadNumber(ctx context.Context, id uint64, squadNumber *uint8) (*domain.PlayerTeam, error) {
	playerTeam, err := s.GetPlayerTeamByID(ctx, id)
	if err != nil {
		return nil, err
	}
	playerTeam.SquadNumber = squadNumber
	if !playerTeam.IsValid() {
		return nil, domain.ErrInvalidData
	}
	if err := s.playerTeamRepository.UpdatePlayerTeam(ctx, playerTeam); err != nil {
		return nil, err
	}
	return playerTeam, nil
}

func (s *PlayerTeamDomainService) DeletePlayerTeam(ctx context.Context, id uint64) error {
	if _, err := s.GetPlayerTeamByID(ctx, id); err != nil {
		return err
	}
	return s.playerTeamRepository.DeletePlayerTeam(ctx, id)
}
