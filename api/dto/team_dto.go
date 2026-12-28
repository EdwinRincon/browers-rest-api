package dto

import (
	"time"
)

type CreateTeamRequest struct {
	FullName  string `json:"full_name" binding:"required,max=35"`
	ShortName string `json:"short_name" binding:"max=5"`
	Shield    string `json:"shield" binding:"omitempty,http_url"`
	IsClub    bool   `json:"is_club"` // Takes the place of the previous club
}

type UpdateTeamRequest struct {
	FullName  *string `json:"full_name,omitempty" binding:"omitempty,max=35"`
	ShortName *string `json:"short_name,omitempty" binding:"omitempty,max=5"`
	Shield    *string `json:"shield,omitempty" binding:"omitempty,len=0|http_url"` // "" removes it
	IsClub    *bool   `json:"is_club,omitempty"`
}

type TeamResponse struct {
	ID        uint64    `json:"id"`
	FullName  string    `json:"full_name"`
	ShortName string    `json:"short_name"`
	Shield    string    `json:"shield"`
	IsClub    bool      `json:"is_club"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TeamShort struct {
	ID        uint64 `json:"id"`
	FullName  string `json:"full_name"`
	ShortName string `json:"short_name"`
	IsClub    bool   `json:"is_club"`
}
