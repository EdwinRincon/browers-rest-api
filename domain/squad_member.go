package domain

import "time"

// SquadMember is a player in the squad of the club in a season.
type SquadMember struct {
	ID          uint64
	PlayerID    uint64
	SeasonID    uint64
	SquadNumber *uint8 // Empty when it is not assigned yet
	CreatedAt   time.Time
	UpdatedAt   time.Time

	// Related entities
	Player *Player
	Season *Season
}

// IsValid validates the squad member according to business rules.
func (m *SquadMember) IsValid() bool {
	return m.PlayerID > 0 &&
		m.SeasonID > 0 &&
		(m.SquadNumber == nil || *m.SquadNumber >= 1 && *m.SquadNumber <= 99)
}
