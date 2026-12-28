package dto

import (
	"time"
)

type CreateTeamRequest struct {
	FullName       string  `json:"full_name" binding:"required,max=35"`
	ShortName      string  `json:"short_name" binding:"required,max=5"`
	PrimaryColor   string  `json:"primary_color" binding:"required,max=10"`
	SecondaryColor string  `json:"secondary_color" binding:"required,max=10"`
	Shield         string  `json:"shield" binding:"required,http_url"`
	NextMatchID    *uint64 `json:"next_match_id,omitempty"`
}

type UpdateTeamRequest struct {
	FullName       *string          `json:"full_name,omitempty" binding:"omitempty,max=35"`
	ShortName      *string          `json:"short_name,omitempty" binding:"omitempty,max=5"`
	PrimaryColor   *string          `json:"primary_color,omitempty" binding:"omitempty,max=10"`
	SecondaryColor *string          `json:"secondary_color,omitempty" binding:"omitempty,max=10"`
	Shield         *string          `json:"shield,omitempty" binding:"omitempty,http_url"`
	NextMatchID    Nullable[uint64] `json:"next_match_id" swaggertype:"integer" extensions:"x-nullable"`
}

type TeamResponse struct {
	ID             uint64      `json:"id"`
	FullName       string      `json:"full_name"`
	ShortName      string      `json:"short_name"`
	PrimaryColor   string      `json:"primary_color"`
	SecondaryColor string      `json:"secondary_color"`
	Shield         string      `json:"shield"`
	NextMatchID    *uint64     `json:"next_match_id,omitempty"`
	NextMatch      *MatchShort `json:"next_match,omitempty"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
}

type TeamShort struct {
	ID        uint64 `json:"id"`
	FullName  string `json:"full_name"`
	ShortName string `json:"short_name"`
}
