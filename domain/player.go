package domain

import "time"

// The age limits catch typing errors in the birth date.
const (
	minPlayerAge = 16
	maxPlayerAge = 80
)

// Player represents a football player in the domain layer.
// This is a pure business entity without infrastructure concerns.
type Player struct {
	ID               uint64
	NickName         string
	BirthDate        *time.Time // Personal data: only administrators can see it
	Height           uint16
	Country          string
	SecondaryCountry string
	Foot             string // L or R
	Position         string // Usual position; each lineup has its own
	Injured          bool
	CareerSummary    string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// IsValid performs basic domain validation for the player.
func (p *Player) IsValid() bool {
	return p.NickName != "" &&
		len(p.NickName) <= 20 &&
		p.Height >= 100 && p.Height <= 220 &&
		len(p.Country) == 2 &&
		(p.Foot == "L" || p.Foot == "R") &&
		p.hasValidAge(time.Now()) &&
		isPosition(p.Position) &&
		len(p.CareerSummary) <= 1000
}

func (p *Player) hasValidAge(now time.Time) bool {
	return p.BirthDate == nil ||
		!p.BirthDate.After(now.AddDate(-minPlayerAge, 0, 0)) && p.BirthDate.After(now.AddDate(-maxPlayerAge, 0, 0))
}
