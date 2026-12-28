package dto

import (
	"time"
)

// CreateSquadMemberRequest adds a player to the squad of a season
type CreateSquadMemberRequest struct {
	PlayerID    uint64 `json:"player_id" binding:"required,min=1"`
	SeasonID    uint64 `json:"season_id" binding:"required,min=1"`
	SquadNumber *uint8 `json:"squad_number" binding:"omitempty,gte=1,lte=99"`
}

// UpdateSquadMemberRequest changes the squad number. Null removes it.
type UpdateSquadMemberRequest struct {
	SquadNumber *uint8 `json:"squad_number" binding:"omitempty,gte=1,lte=99"`
}

type SquadMemberResponse struct {
	ID          uint64      `json:"id"`
	SquadNumber *uint8      `json:"squad_number"`
	Player      PlayerShort `json:"player"`
	Season      SeasonShort `json:"season"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}
