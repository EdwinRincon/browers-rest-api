package dto

import (
	"time"
)

type CreateMatchRequest struct {
	Status     string    `json:"status" binding:"required,oneof=scheduled in_progress completed postponed cancelled"`
	Kickoff    time.Time `json:"kickoff" binding:"required"`
	Location   string    `json:"location" binding:"max=35"`
	HomeGoals  uint8     `json:"home_goals"`
	AwayGoals  uint8     `json:"away_goals"`
	HomeTeamID uint64    `json:"home_team_id" binding:"required"`
	AwayTeamID uint64    `json:"away_team_id" binding:"required"`
	SeasonID   uint64    `json:"season_id" binding:"required"`
}

type UpdateMatchRequest struct {
	Status     *string    `json:"status,omitempty" binding:"omitempty,oneof=scheduled in_progress completed postponed cancelled"`
	Kickoff    *time.Time `json:"kickoff,omitempty" binding:"omitempty"`
	Location   *string    `json:"location,omitempty" binding:"omitempty,max=35"`
	HomeGoals  *uint8     `json:"home_goals,omitempty"`
	AwayGoals  *uint8     `json:"away_goals,omitempty"`
	HomeTeamID *uint64    `json:"home_team_id,omitempty"`
	AwayTeamID *uint64    `json:"away_team_id,omitempty"`
	SeasonID   *uint64    `json:"season_id,omitempty"`
	UpdatedAt  time.Time  `json:"updated_at" binding:"required"` // The one of the match when it was read
}

type MatchResponse struct {
	ID        uint64       `json:"id"`
	Status    string       `json:"status"`
	Kickoff   time.Time    `json:"kickoff"`
	Location  string       `json:"location"`
	HomeGoals uint8        `json:"home_goals"`
	AwayGoals uint8        `json:"away_goals"`
	HomeTeam  TeamShort    `json:"home_team,omitempty"`
	AwayTeam  TeamShort    `json:"away_team,omitempty"`
	Season    SeasonShort  `json:"season,omitempty"`
	MVPPlayer *PlayerShort `json:"mvp_player,omitempty"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}
