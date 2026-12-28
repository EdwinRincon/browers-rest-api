package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// matchStore holds match 1, between the club (team 1) and team 2, and match 3, between two rivals.
type matchStore struct {
	domain.MatchRepository
	players []domain.MatchPlayer
	writes  int
}

func (s *matchStore) GetMatchByID(_ context.Context, id uint64) (*domain.Match, error) {
	if id != 1 && id != 3 {
		return nil, nil
	}
	return &domain.Match{ID: id, Status: "completed", HomeTeamID: 1, AwayTeamID: 2, SeasonID: 1,
		HomeTeam: &domain.Team{ID: 1, IsClub: id == 1}, AwayTeam: &domain.Team{ID: 2}}, nil
}

func (s *matchStore) GetMatchPlayers(context.Context, uint64) ([]domain.MatchPlayer, error) {
	return s.players, nil
}

func (s *matchStore) SaveMatchPlayers(_ context.Context, _ uint64, players []domain.MatchPlayer, _ *uint64, _ time.Time) error {
	s.players = players
	s.writes++
	return nil
}

func (s *matchStore) UpdateMatch(context.Context, uint64, *domain.Match) error {
	s.writes++
	return nil
}

// squadStore gives the club 12 players in season 1: 1 to 12.
type squadStore struct{ domain.SquadMemberRepository }

func (squadStore) GetPaginatedSquadMembers(_ context.Context, seasonID *uint64, _, _ string, _, _ int) ([]domain.SquadMember, int64, error) {
	var squad []domain.SquadMember
	for i := range uint64(12) {
		squad = append(squad, domain.SquadMember{PlayerID: i + 1, SeasonID: *seasonID})
	}
	return squad, 12, nil
}

// noFollowers is for the tests where nobody follows the matches.
type noFollowers struct{}

func (noFollowers) Publish(context.Context, uint64) *domain.LiveMatch { return nil }

func starters(count int) []domain.MatchPlayer {
	var players []domain.MatchPlayer
	for i := range count {
		players = append(players, domain.MatchPlayer{PlayerID: uint64(i) + 1, Position: "del", Starting: true})
	}
	return players
}

func TestSaveMatchPlayersRules(t *testing.T) {
	substitute := domain.MatchPlayer{PlayerID: 12, Position: "por"}
	mvp, outsider := uint64(1), uint64(12)
	tests := []struct {
		name    string
		match   uint64
		players []domain.MatchPlayer
		mvp     *uint64
		want    error
	}{
		{"starters and a substitute", 1, append(starters(7), substitute), &mvp, nil},
		{"nobody", 1, nil, nil, nil},
		{"missing match", 2, nil, nil, domain.ErrRecordNotFound},
		{"match between rivals", 3, starters(7), nil, domain.ErrNotClubMatch},
		{"eight starters", 1, starters(8), nil, domain.ErrTooManyStarters},
		{"player twice", 1, append(starters(1), starters(1)...), nil, domain.ErrInvalidData},
		{"player outside the squad", 1, []domain.MatchPlayer{{PlayerID: 13, Position: "del"}}, nil, domain.ErrPlayerNotInSquad},
		{"unknown position", 1, []domain.MatchPlayer{{PlayerID: 1, Position: "goalie"}}, nil, domain.ErrInvalidData},
		{"MVP outside the match", 1, starters(1), &outsider, domain.ErrMVPNotInMatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &matchStore{}
			_, err := NewMatchDomainService(store, squadStore{}, noFollowers{}).SaveMatchPlayers(context.Background(), tt.match, tt.players, tt.mvp, time.Time{})
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
			if saved := store.writes == 1; saved != (tt.want == nil) {
				t.Errorf("saved = %t", saved)
			}
		})
	}
}

func TestMatchWithPlayersKeepsTheClubAndTheSeason(t *testing.T) {
	for name, tt := range map[string]struct {
		change func(*domain.Match)
		want   error
	}{
		"score":         {func(m *domain.Match) { m.HomeGoals = 3 }, nil},
		"rival":         {func(m *domain.Match) { m.AwayTeamID = 3 }, nil},
		"home and away": {func(m *domain.Match) { m.HomeTeamID, m.AwayTeamID = 2, 1 }, nil},
		"no club":       {func(m *domain.Match) { m.HomeTeamID = 3 }, domain.ErrMatchHasPlayers},
		"season":        {func(m *domain.Match) { m.SeasonID = 2 }, domain.ErrMatchHasPlayers},
	} {
		for _, players := range [][]domain.MatchPlayer{starters(1), nil} {
			store := &matchStore{players: players}
			match, _ := store.GetMatchByID(context.Background(), 1)
			tt.change(match)
			want := tt.want
			if len(players) == 0 {
				want = nil
			}
			if _, err := NewMatchDomainService(store, squadStore{}, noFollowers{}).UpdateMatch(context.Background(), 1, match); !errors.Is(err, want) {
				t.Errorf("change the %s with %d players: error = %v, want %v", name, len(players), err, want)
			}
		}
	}
}
