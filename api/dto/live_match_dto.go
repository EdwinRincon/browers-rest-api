package dto

import "time"

type AddGoalRequest struct {
	TeamID     uint64  `json:"team_id" binding:"required"`
	PlayerID   *uint64 `json:"player_id,omitempty"`    // Scorer, from the lineup of the club
	LastGoalID uint64  `json:"last_goal_id,omitempty"` // Last goal that the administrator has seen, if any
}

type GoalResponse struct {
	ID       uint64       `json:"id"`
	TeamID   uint64       `json:"team_id"`
	Player   *PlayerShort `json:"player,omitempty"`
	ScoredAt time.Time    `json:"scored_at"`
}

// LiveMatchResponse is the state of a match, sent whenever it changes.
type LiveMatchResponse struct {
	Status    string           `json:"status"`
	HomeGoals uint8            `json:"home_goals"`
	AwayGoals uint8            `json:"away_goals"`
	Goals     []GoalResponse   `json:"goals"`
	Cameras   []CameraResponse `json:"cameras"`
}
