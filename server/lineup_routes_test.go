package server

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/domain"
)

type matchStore struct{ domain.MatchRepository }

func (matchStore) GetMatchByID(_ context.Context, id uint64) (*domain.Match, error) {
	return &domain.Match{ID: id}, nil
}

type playerStore struct{ domain.PlayerRepository }

func (playerStore) GetPlayerByID(_ context.Context, id uint64) (*domain.Player, error) {
	return &domain.Player{ID: id}, nil
}

// lineupStore returns one lineup whose position tells which query ran.
type lineupStore struct{ domain.LineupRepository }

func (lineupStore) GetLineupsByMatchID(_ context.Context, id uint64) ([]domain.Lineup, error) {
	return []domain.Lineup{{Position: "all", MatchID: id}}, nil
}

func (lineupStore) GetStartingLineupsByMatchID(_ context.Context, id uint64) ([]domain.Lineup, error) {
	return []domain.Lineup{{Position: "starting", MatchID: id}}, nil
}

func (lineupStore) GetSubstitutesLineupsByMatchID(_ context.Context, id uint64) ([]domain.Lineup, error) {
	return []domain.Lineup{{Position: "substitutes", MatchID: id}}, nil
}

func (lineupStore) GetLineupsByPlayerID(_ context.Context, id uint64) ([]domain.Lineup, error) {
	return []domain.Lineup{{Position: "player", PlayerID: id}}, nil
}

func TestLineupRoutesReadTheirPathParameter(t *testing.T) {
	a := newApp(t)
	tests := []struct {
		path string
		want dto.LineupResponse
	}{
		{"/api/matches/7/lineups", dto.LineupResponse{Position: "all", MatchID: 7}},
		{"/api/lineups/match/7/starting", dto.LineupResponse{Position: "starting", MatchID: 7}},
		{"/api/lineups/match/7/substitutes", dto.LineupResponse{Position: "substitutes", MatchID: 7}},
		{"/api/players/7/lineups", dto.LineupResponse{Position: "player", PlayerID: 7}},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			w := a.do(http.MethodGet, tt.path, a.token("fan-id"), nil)
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d; body: %s", w.Code, w.Body)
			}
			var response struct {
				Data []dto.LineupResponse `json:"data"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			if len(response.Data) != 1 || response.Data[0] != tt.want {
				t.Errorf("lineups = %+v, want %+v", response.Data, tt.want)
			}
		})
	}
}
