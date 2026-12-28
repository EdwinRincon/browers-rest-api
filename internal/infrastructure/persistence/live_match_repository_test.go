package persistence_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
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
	if err := matches.SaveMatchPlayers(ctx, 1, lineup, nil, readTime(t, matches, 1)); err != nil {
		t.Fatal(err)
	}
	goal := func(team uint64, player *uint64, last uint64) error {
		return live.AddGoal(ctx, &domain.Goal{MatchID: 1, TeamID: team, PlayerID: player, ScoredAt: time.Now()}, last)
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

	expect("goal before the match", goal(1, nil, 0), domain.ErrMatchNotInPlay, "scheduled", 1, 2, 0, 0)
	expect("start", live.StartMatch(ctx, 1), nil, "in_progress", 0, 0, 0, 0)
	expect("start twice", live.StartMatch(ctx, 1), domain.ErrMatchNotPending, "in_progress", 0, 0, 0, 0)
	expect("undo nothing", live.UndoGoal(ctx, 1, 0), domain.ErrScoreChanged, "in_progress", 0, 0, 0, 0)
	expect("goal", goal(1, &scorer, 0), nil, "in_progress", 1, 0, 1, 1)
	expect("the same goal again", goal(1, &scorer, 0), domain.ErrScoreChanged, "in_progress", 1, 0, 1, 1)
	first := lastGoalID(t, live)
	expect("goal of an absent player", goal(1, &outsider, first), domain.ErrPlayerNotInMatch, "in_progress", 1, 0, 1, 1)
	expect("goal of the rival", goal(2, nil, first), nil, "in_progress", 1, 1, 1, 2)
	second := lastGoalID(t, live)
	expect("undo the first of two", live.UndoGoal(ctx, 1, first), domain.ErrScoreChanged, "in_progress", 1, 1, 1, 2)
	expect("undo the rival", live.UndoGoal(ctx, 1, second), nil, "in_progress", 1, 0, 1, 1)
	expect("undo it again", live.UndoGoal(ctx, 1, second), domain.ErrScoreChanged, "in_progress", 1, 0, 1, 1)
	if noted, err := live.GetGoals(ctx, 1); err != nil || noted[0].Player == nil || noted[0].Player.NickName != "A1" {
		t.Errorf("goals = %+v, %v; want the name of the scorer", noted, err)
	}
	expect("undo the club", live.UndoGoal(ctx, 1, first), nil, "in_progress", 0, 0, 0, 0)

	// Several administrators note the same goal at the same time
	var all sync.WaitGroup
	var added atomic.Int64
	for range 10 {
		all.Go(func() {
			if err := goal(2, nil, 0); err == nil {
				added.Add(1)
			} else if !errors.Is(err, domain.ErrScoreChanged) {
				t.Error(err)
			}
		})
	}
	all.Wait()
	if added.Load() != 1 {
		t.Errorf("%d administrators added the goal, want 1", added.Load())
	}
	expect("simultaneous goals", nil, nil, "in_progress", 0, 1, 0, 1)

	expect("finish", live.FinishMatch(ctx, 1), nil, "completed", 0, 1, 0, 1)
	expect("finish twice", live.FinishMatch(ctx, 1), domain.ErrMatchNotInPlay, "completed", 0, 1, 0, 1)
	if err := matches.DeleteMatch(ctx, 1); err != nil {
		t.Errorf("delete a match with goals: %v", err)
	}
}

func lastGoalID(t *testing.T, live domain.LiveMatchRepository) uint64 {
	t.Helper()
	goals, err := live.GetGoals(context.Background(), 1)
	if err != nil || len(goals) == 0 {
		t.Fatalf("goals = %v, %v", goals, err)
	}
	return goals[len(goals)-1].ID
}
