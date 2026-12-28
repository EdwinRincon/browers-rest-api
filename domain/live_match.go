package domain

import (
	"context"
	"time"
)

// Goal is a goal noted while its match was in play.
type Goal struct {
	ID       uint64
	MatchID  uint64
	TeamID   uint64  // The team that gets the goal
	PlayerID *uint64 // Empty for the rivals, own goals and unknown scorers
	ScoredAt time.Time

	Player *Player
}

// LiveMatch is what the followers of a match see.
type LiveMatch struct {
	Match   *Match
	Goals   []Goal      // In the order they were scored
	Cameras []Broadcast // The open ones
}

// LiveMatchRepository changes a match while it is played. Each method checks the status of the
// match and changes everything in one step, so that two administrators can use it at once.
type LiveMatchRepository interface {
	// StartMatch begins at 0-0. It returns ErrMatchNotPending unless the match is still to be played.
	StartMatch(ctx context.Context, matchID uint64) error
	// FinishMatch, AddGoal and UndoGoal return ErrMatchNotInPlay unless it is in play.
	FinishMatch(ctx context.Context, matchID uint64) error
	// AddGoal also adds the goal to the score and to the data of the player. It returns
	// ErrScoreChanged unless the last goal is the given one, zero before the first: a repeated
	// request, or two administrators who note the same goal, add it only once.
	AddGoal(ctx context.Context, goal *Goal, lastGoalID uint64) error
	// UndoGoal reverts AddGoal. It returns ErrScoreChanged unless the goal is the last one.
	UndoGoal(ctx context.Context, matchID, goalID uint64) error
	GetGoals(ctx context.Context, matchID uint64) ([]Goal, error)
}

// LiveFeed delivers the changes of a match to its followers.
type LiveFeed interface {
	Publish(live LiveMatch)
	// Follow returns a channel with the changes from now on. A slow follower gets only the last
	// one. The channel closes when the server stops. Call stop when the follower leaves.
	Follow(matchID uint64) (changes <-chan LiveMatch, stop func())
}
