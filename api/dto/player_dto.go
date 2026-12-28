package dto

import (
	"time"
)

type CreatePlayerRequest struct {
	NickName         string     `json:"nick_name" binding:"required,max=20" example:"messi"`
	Height           uint16     `json:"height" binding:"required" example:"170"`
	Country          string     `json:"country_iso2" binding:"required,len=2" example:"ES"`
	SecondaryCountry string     `json:"secondary_country_iso2,omitempty" binding:"omitempty,len=2" example:"AR"`
	Foot             string     `json:"foot" binding:"required,oneof=L R" example:"R"`
	BirthDate        *time.Time `json:"birth_date" format:"date-time"`
	Position         string     `json:"position" binding:"required,oneof=por ceni cenm cend lati med latd del deli deld" example:"del"`
	Injured          bool       `json:"injured" example:"false"`
	CareerSummary    string     `json:"career_summary" example:"Veteran striker with good aerial ability."`
}

type UpdatePlayerRequest struct {
	NickName         *string             `json:"nick_name,omitempty" binding:"omitempty,max=20"`
	Height           *uint16             `json:"height,omitempty" binding:"omitempty,gte=100,lte=250"`
	Country          *string             `json:"country_iso2,omitempty" binding:"omitempty,len=2"`
	SecondaryCountry *string             `json:"secondary_country_iso2,omitempty" binding:"omitempty,len=0|len=2"` // "" removes it
	Foot             *string             `json:"foot,omitempty" binding:"omitempty,oneof=L R"`
	BirthDate        Nullable[time.Time] `json:"birth_date" swaggertype:"string" format:"date-time" extensions:"x-nullable"`
	Position         *string             `json:"position,omitempty" binding:"omitempty,oneof=por ceni cenm cend lati med latd del deli deld"`
	Injured          *bool               `json:"injured,omitempty"`
	CareerSummary    *string             `json:"career_summary"`
}

type PlayerResponse struct {
	ID               uint64     `json:"id"`
	NickName         string     `json:"nick_name"`
	Height           uint16     `json:"height"`
	Country          string     `json:"country_iso2"`
	SecondaryCountry string     `json:"secondary_country_iso2,omitempty"`
	Foot             string     `json:"foot"`
	BirthDate        *time.Time `json:"birth_date"`
	Position         string     `json:"position"`
	Injured          bool       `json:"injured"`
	CareerSummary    string     `json:"career_summary,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// PublicPlayerResponse is what visitors can see. It leaves out the birth date and the injuries:
// personal data that only the administrators need.
type PublicPlayerResponse struct {
	ID               uint64 `json:"id"`
	NickName         string `json:"nick_name"`
	Height           uint16 `json:"height"`
	Country          string `json:"country_iso2"`
	SecondaryCountry string `json:"secondary_country_iso2,omitempty"`
	Foot             string `json:"foot"`
	Position         string `json:"position"`
	CareerSummary    string `json:"career_summary,omitempty"`
	SquadNumber      *uint8 `json:"squad_number"` // In the current season
	PlayerTotals
}

type PlayerShort struct {
	ID       uint64 `json:"id"`
	NickName string `json:"nick_name"`
	Position string `json:"position"`
}
