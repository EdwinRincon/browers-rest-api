package dto

import (
	"time"
)

// CreatePlayerTeamRequest adds a player to the squad of a team in a season
type CreatePlayerTeamRequest struct {
	PlayerID    uint64 `json:"player_id" binding:"required,min=1"`
	TeamID      uint64 `json:"team_id" binding:"required,min=1"`
	SeasonID    uint64 `json:"season_id" binding:"required,min=1"`
	SquadNumber *uint8 `json:"squad_number" binding:"omitempty,gte=1,lte=99"`
}

// UpdatePlayerTeamRequest changes the squad number. Null removes it.
type UpdatePlayerTeamRequest struct {
	SquadNumber *uint8 `json:"squad_number" binding:"omitempty,gte=1,lte=99"`
}

type PlayerTeamResponse struct {
	ID          uint64      `json:"id"`
	SquadNumber *uint8      `json:"squad_number"`
	Player      PlayerShort `json:"player"`
	Team        TeamShort   `json:"team"`
	Season      SeasonShort `json:"season"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}
