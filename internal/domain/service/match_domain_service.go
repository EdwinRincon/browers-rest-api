package service

import (
	"context"
	"slices"
	"time"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// maxSquadSize is far above the size of a real squad: it only bounds the query.
const maxSquadSize = 500

// matchPublisher sends the changes of a match to the people who follow it.
type matchPublisher interface {
	Publish(ctx context.Context, matchID uint64) *domain.LiveMatch
}

type MatchDomainService struct {
	matchRepository       domain.MatchRepository
	squadMemberRepository domain.SquadMemberRepository
	publisher             matchPublisher
}

func NewMatchDomainService(matchRepository domain.MatchRepository, squadMemberRepository domain.SquadMemberRepository, publisher matchPublisher) *MatchDomainService {
	return &MatchDomainService{
		matchRepository:       matchRepository,
		squadMemberRepository: squadMemberRepository,
		publisher:             publisher,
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

	// The players of a match belong to the squad of the club in its season
	clubID := existingMatch.ClubID()
	if clubID != 0 && (match.SeasonID != existingMatch.SeasonID || !match.HasTeam(clubID)) {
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
	s.publisher.Publish(ctx, id)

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

// GetMatchPlayers retrieves the lineup of the club in a match, with what each player did
func (s *MatchDomainService) GetMatchPlayers(ctx context.Context, matchID uint64) ([]domain.MatchPlayer, error) {
	if _, err := s.GetMatchByID(ctx, matchID); err != nil {
		return nil, err
	}
	return s.matchRepository.GetMatchPlayers(ctx, matchID)
}

// SaveMatchPlayers replaces the players and the MVP of a match, unless it has changed since readAt
func (s *MatchDomainService) SaveMatchPlayers(ctx context.Context, matchID uint64, players []domain.MatchPlayer, mvpPlayerID *uint64, readAt time.Time) ([]domain.MatchPlayer, error) {
	match, err := s.GetMatchByID(ctx, matchID)
	if err != nil {
		return nil, err
	}
	if match.ClubID() == 0 {
		return nil, domain.ErrNotClubMatch
	}
	if err := s.checkMatchPlayers(ctx, match.SeasonID, players); err != nil {
		return nil, err
	}
	if mvpPlayerID != nil && !slices.ContainsFunc(players, func(p domain.MatchPlayer) bool { return p.PlayerID == *mvpPlayerID }) {
		return nil, domain.ErrMVPNotInMatch
	}

	if err := s.matchRepository.SaveMatchPlayers(ctx, matchID, players, mvpPlayerID, readAt); err != nil {
		return nil, err
	}
	return s.matchRepository.GetMatchPlayers(ctx, matchID)
}

// checkMatchPlayers checks that each player appears once and is in the squad of the season,
// and that there are not too many starters.
func (s *MatchDomainService) checkMatchPlayers(ctx context.Context, seasonID uint64, players []domain.MatchPlayer) error {
	seen := make(map[uint64]bool, len(players))
	starters := 0
	for i := range players {
		player := &players[i]
		if !player.IsValid() || seen[player.PlayerID] {
			return domain.ErrInvalidData
		}
		seen[player.PlayerID] = true
		if player.Starting {
			starters++
		}
	}
	if starters > domain.MaxStarters {
		return domain.ErrTooManyStarters
	}

	members, _, err := s.squadMemberRepository.GetPaginatedSquadMembers(ctx, &seasonID, "id", "asc", 0, maxSquadSize)
	if err != nil {
		return err
	}
	squad := make(map[uint64]bool, len(members))
	for _, member := range members {
		squad[member.PlayerID] = true
	}
	for _, player := range players {
		if !squad[player.PlayerID] {
			return domain.ErrPlayerNotInSquad
		}
	}
	return nil
}
