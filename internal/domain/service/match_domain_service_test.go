package service

import (
	"context"
	"errors"
	"testing"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// matchStore holds match 1, between the teams 1 and 2.
type matchStore struct {
	domain.MatchRepository
	players []domain.MatchPlayer
	writes  int
}

func (s *matchStore) GetMatchByID(_ context.Context, id uint64) (*domain.Match, error) {
	if id != 1 {
		return nil, nil
	}
	return &domain.Match{ID: 1, Status: "completed", Location: "Home Ground", HomeTeamID: 1, AwayTeamID: 2, SeasonID: 1}, nil
}

func (s *matchStore) GetMatchPlayers(context.Context, uint64) ([]domain.MatchPlayer, error) {
	return s.players, nil
}

func (s *matchStore) SaveMatchPlayers(_ context.Context, _ uint64, players []domain.MatchPlayer, _ *uint64) error {
	s.players = players
	s.writes++
	return nil
}

func (s *matchStore) UpdateMatch(context.Context, uint64, *domain.Match) error {
	s.writes++
	return nil
}

// squadStore gives each team 12 players: 101 to 112 in team 1, 201 to 212 in team 2.
type squadStore struct{ domain.PlayerTeamRepository }

func (squadStore) GetPaginatedPlayerTeams(_ context.Context, filter domain.PlayerTeamFilter, _, _ string, _, _ int) ([]domain.PlayerTeam, int64, error) {
	var squad []domain.PlayerTeam
	for i := range uint64(12) {
		squad = append(squad, domain.PlayerTeam{PlayerID: *filter.TeamID*100 + i + 1, TeamID: *filter.TeamID})
	}
	return squad, 12, nil
}

func starters(team uint64, count int) []domain.MatchPlayer {
	var players []domain.MatchPlayer
	for i := range count {
		players = append(players, domain.MatchPlayer{PlayerID: team*100 + uint64(i) + 1, TeamID: team, Position: "del", Starting: true})
	}
	return players
}

func TestSaveMatchPlayersRules(t *testing.T) {
	substitute := domain.MatchPlayer{PlayerID: 112, TeamID: 1, Position: "por"}
	mvp, outsider := uint64(101), uint64(112)
	tests := []struct {
		name    string
		match   uint64
		players []domain.MatchPlayer
		mvp     *uint64
		want    error
	}{
		{"both teams", 1, append(append(starters(1, 7), starters(2, 7)...), substitute), &mvp, nil},
		{"nobody", 1, nil, nil, nil},
		{"missing match", 2, nil, nil, domain.ErrRecordNotFound},
		{"eight starters", 1, starters(1, 8), nil, domain.ErrTooManyStarters},
		{"player twice", 1, append(starters(1, 1), starters(1, 1)...), nil, domain.ErrInvalidData},
		{"team of another match", 1, starters(3, 1), nil, domain.ErrInvalidData},
		{"player of the other team", 1, []domain.MatchPlayer{{PlayerID: 201, TeamID: 1, Position: "del"}}, nil, domain.ErrPlayerNotInSquad},
		{"unknown position", 1, []domain.MatchPlayer{{PlayerID: 101, TeamID: 1, Position: "goalie"}}, nil, domain.ErrInvalidData},
		{"MVP outside the match", 1, starters(1, 1), &outsider, domain.ErrMVPNotInMatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &matchStore{}
			_, err := NewMatchDomainService(store, squadStore{}).SaveMatchPlayers(context.Background(), tt.match, tt.players, tt.mvp)
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
			if saved := store.writes == 1; saved != (tt.want == nil) {
				t.Errorf("saved = %t", saved)
			}
		})
	}
}

func TestMatchWithPlayersKeepsItsTeams(t *testing.T) {
	store := &matchStore{players: starters(1, 1)}
	service := NewMatchDomainService(store, squadStore{})
	ctx := context.Background()

	match, _ := store.GetMatchByID(ctx, 1)
	match.HomeGoals = 3
	if _, err := service.UpdateMatch(ctx, 1, match); err != nil {
		t.Errorf("change the score: %v", err)
	}
	match.AwayTeamID = 3
	if _, err := service.UpdateMatch(ctx, 1, match); !errors.Is(err, domain.ErrMatchHasPlayers) {
		t.Errorf("change a team: error = %v, want ErrMatchHasPlayers", err)
	}
	store.players = nil
	if _, err := service.UpdateMatch(ctx, 1, match); err != nil {
		t.Errorf("change a team without players: %v", err)
	}
}
