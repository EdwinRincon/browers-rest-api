package service

import (
	"context"
	"slices"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// maxSquadSize is far above the size of a real squad: it only bounds the query.
const maxSquadSize = 500

type MatchDomainService struct {
	matchRepository      domain.MatchRepository
	playerTeamRepository domain.PlayerTeamRepository
}

func NewMatchDomainService(matchRepository domain.MatchRepository, playerTeamRepository domain.PlayerTeamRepository) *MatchDomainService {
	return &MatchDomainService{
		matchRepository:      matchRepository,
		playerTeamRepository: playerTeamRepository,
	}
}

func (s *MatchDomainService) CreateMatch(ctx context.Context, match *domain.Match) (*domain.Match, error) {
	if !match.IsValid() {
		return nil, domain.ErrInvalidData
	}
	if err := s.matchRepository.CreateMatch(ctx, match); err != nil {
		return nil, err
	}
	return match, nil
}

func (s *MatchDomainService) GetMatchByID(ctx context.Context, id uint64) (*domain.Match, error) {
	match, err := s.matchRepository.GetMatchByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if match == nil {
		return nil, domain.ErrRecordNotFound
	}
	return match, nil
}

// GetPaginatedMatches retrieves one page of the matches that pass the filter
func (s *MatchDomainService) GetPaginatedMatches(ctx context.Context, filter domain.MatchFilter, sort string, order string, page int, pageSize int) ([]domain.Match, int64, error) {
	return s.matchRepository.GetPaginatedMatches(ctx, filter, sort, order, page, pageSize)
}

// GetNextMatchByTeamID retrieves the next scheduled match for a team
func (s *MatchDomainService) GetNextMatchByTeamID(ctx context.Context, teamID uint64) (*domain.Match, error) {
	return s.matchRepository.GetNextMatchByTeamID(ctx, teamID)
}

func (s *MatchDomainService) UpdateMatch(ctx context.Context, id uint64, match *domain.Match) (*domain.Match, error) {
	// First check if match exists
	existingMatch, err := s.matchRepository.GetMatchByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existingMatch == nil {
		return nil, domain.ErrRecordNotFound
	}

	if !match.IsValid() {
		return nil, domain.ErrInvalidData
	}

	// The players of a match belong to the squads of its teams in its season
	if match.SeasonID != existingMatch.SeasonID || match.HomeTeamID != existingMatch.HomeTeamID || match.AwayTeamID != existingMatch.AwayTeamID {
		players, err := s.matchRepository.GetMatchPlayers(ctx, id)
		if err != nil {
			return nil, err
		}
		if len(players) > 0 {
			return nil, domain.ErrMatchHasPlayers
		}
	}

	if err := s.matchRepository.UpdateMatch(ctx, id, match); err != nil {
		return nil, err
	}

	// Return the updated match
	return s.matchRepository.GetMatchByID(ctx, id)
}

// DeleteMatch deletes a match by its ID
func (s *MatchDomainService) DeleteMatch(ctx context.Context, id uint64) error {
	// First check if match exists
	existingMatch, err := s.matchRepository.GetMatchByID(ctx, id)
	if err != nil {
		return err
	}
	if existingMatch == nil {
		return domain.ErrRecordNotFound
	}

	return s.matchRepository.DeleteMatch(ctx, id)
}

// GetMatchPlayers retrieves the lineups of a match, with what each player did
func (s *MatchDomainService) GetMatchPlayers(ctx context.Context, matchID uint64) ([]domain.MatchPlayer, error) {
	if _, err := s.GetMatchByID(ctx, matchID); err != nil {
		return nil, err
	}
	return s.matchRepository.GetMatchPlayers(ctx, matchID)
}

// SaveMatchPlayers replaces the players and the MVP of a match
func (s *MatchDomainService) SaveMatchPlayers(ctx context.Context, matchID uint64, players []domain.MatchPlayer, mvpPlayerID *uint64) ([]domain.MatchPlayer, error) {
	match, err := s.GetMatchByID(ctx, matchID)
	if err != nil {
		return nil, err
	}
	if err := s.checkMatchPlayers(ctx, match, players); err != nil {
		return nil, err
	}
	if mvpPlayerID != nil && !slices.ContainsFunc(players, func(p domain.MatchPlayer) bool { return p.PlayerID == *mvpPlayerID }) {
		return nil, domain.ErrMVPNotInMatch
	}

	if err := s.matchRepository.SaveMatchPlayers(ctx, matchID, players, mvpPlayerID); err != nil {
		return nil, err
	}
	return s.matchRepository.GetMatchPlayers(ctx, matchID)
}

// checkMatchPlayers checks that each player appears once and is in the squad of a team of
// the match, and that no team has too many starters.
func (s *MatchDomainService) checkMatchPlayers(ctx context.Context, match *domain.Match, players []domain.MatchPlayer) error {
	seen := make(map[uint64]bool, len(players))
	starters := make(map[uint64]int, 2)
	for i := range players {
		player := &players[i]
		if !player.IsValid() || !match.HasTeam(player.TeamID) || seen[player.PlayerID] {
			return domain.ErrInvalidData
		}
		seen[player.PlayerID] = true
		if player.Starting {
			starters[player.TeamID]++
			if starters[player.TeamID] > domain.MaxStarters {
				return domain.ErrTooManyStarters
			}
		}
	}

	type place struct{ team, player uint64 }
	squads := make(map[place]bool)
	for _, teamID := range []uint64{match.HomeTeamID, match.AwayTeamID} {
		filter := domain.PlayerTeamFilter{SeasonID: &match.SeasonID, TeamID: &teamID}
		squad, _, err := s.playerTeamRepository.GetPaginatedPlayerTeams(ctx, filter, "id", "asc", 0, maxSquadSize)
		if err != nil {
			return err
		}
		for _, member := range squad {
			squads[place{teamID, member.PlayerID}] = true
		}
	}
	for _, player := range players {
		if !squads[place{player.TeamID, player.PlayerID}] {
			return domain.ErrPlayerNotInSquad
		}
	}
	return nil
}
