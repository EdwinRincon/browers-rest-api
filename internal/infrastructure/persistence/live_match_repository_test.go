package persistence_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence"
)

func TestLiveMatch(t *testing.T) {
	db := newTestDB(t)
	createLeague(t, db)
	ctx := context.Background()
	matches, live := persistence.NewMatchRepository(db), persistence.NewLiveMatchRepository(db)
	if err := matches.CreateMatch(ctx, newMatch(time.Now())); err != nil {
		t.Fatal(err)
	}
	scorer, outsider := uint64(1), uint64(2)
	lineup := []domain.MatchPlayer{{PlayerID: scorer, Position: "del", Starting: true}}
	if err := matches.SaveMatchPlayers(ctx, 1, lineup, nil); err != nil {
		t.Fatal(err)
	}
	goal := func(team uint64, player *uint64) error {
		return live.AddGoal(ctx, &domain.Goal{MatchID: 1, TeamID: team, PlayerID: player, ScoredAt: time.Now()})
	}
	expect := func(step string, err, want error, status string, home, away, scored uint8, goals int) {
		t.Helper()
		if !errors.Is(err, want) {
			t.Fatalf("%s: error = %v, want %v", step, err, want)
		}
		match, err := matches.GetMatchByID(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if match.Status != status || match.HomeGoals != home || match.AwayGoals != away {
			t.Errorf("%s: %s %d-%d, want %s %d-%d", step, match.Status, match.HomeGoals, match.AwayGoals, status, home, away)
		}
		players, err := matches.GetMatchPlayers(ctx, 1)
		if err != nil || players[0].Goals != scored {
			t.Errorf("%s: goals of the player = %d, %v; want %d", step, players[0].Goals, err, scored)
		}
		noted, err := live.GetGoals(ctx, 1)
		if err != nil || len(noted) != goals {
			t.Errorf("%s: %d goals, %v; want %d", step, len(noted), err, goals)
		}
	}

	expect("goal before the match", goal(1, nil), domain.ErrMatchNotInPlay, "scheduled", 1, 2, 0, 0)
	expect("start", live.StartMatch(ctx, 1), nil, "in_progress", 0, 0, 0, 0)
	expect("start twice", live.StartMatch(ctx, 1), domain.ErrMatchNotPending, "in_progress", 0, 0, 0, 0)
	expect("undo nothing", live.UndoLastGoal(ctx, 1), domain.ErrRecordNotFound, "in_progress", 0, 0, 0, 0)
	expect("goal", goal(1, &scorer), nil, "in_progress", 1, 0, 1, 1)
	expect("goal of an absent player", goal(1, &outsider), domain.ErrPlayerNotInMatch, "in_progress", 1, 0, 1, 1)
	expect("goal of the rival", goal(2, nil), nil, "in_progress", 1, 1, 1, 2)
	expect("undo the rival", live.UndoLastGoal(ctx, 1), nil, "in_progress", 1, 0, 1, 1)
	if noted, err := live.GetGoals(ctx, 1); err != nil || noted[0].Player == nil || noted[0].Player.NickName != "A1" {
		t.Errorf("goals = %+v, %v; want the name of the scorer", noted, err)
	}
	expect("undo the club", live.UndoLastGoal(ctx, 1), nil, "in_progress", 0, 0, 0, 0)

	// Two administrators at the same time
	var both sync.WaitGroup
	for range 10 {
		both.Go(func() {
			if err := goal(2, nil); err != nil {
				t.Error(err)
			}
		})
	}
	both.Wait()
	expect("simultaneous goals", nil, nil, "in_progress", 0, 10, 0, 10)

	expect("finish", live.FinishMatch(ctx, 1), nil, "completed", 0, 10, 0, 10)
	expect("finish twice", live.FinishMatch(ctx, 1), domain.ErrMatchNotInPlay, "completed", 0, 10, 0, 10)
	if err := matches.DeleteMatch(ctx, 1); err != nil {
		t.Errorf("delete a match with goals: %v", err)
	}
}
