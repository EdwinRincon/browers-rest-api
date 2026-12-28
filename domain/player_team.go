package domain

import "time"

// PlayerTeam is a place in the squad of a team in a season.
type PlayerTeam struct {
	ID          uint64
	PlayerID    uint64
	TeamID      uint64
	SeasonID    uint64
	SquadNumber *uint8 // Empty when it is not assigned yet
	CreatedAt   time.Time
	UpdatedAt   time.Time

	// Related entities
	Player *Player
	Team   *Team
	Season *Season
}

// IsValid validates the PlayerTeam domain entity according to business rules.
func (pt *PlayerTeam) IsValid() bool {
	return pt.PlayerID > 0 &&
		pt.TeamID > 0 &&
		pt.SeasonID > 0 &&
		(pt.SquadNumber == nil || *pt.SquadNumber >= 1 && *pt.SquadNumber <= 99)
}
