package domain

import (
	"time"
	"unicode/utf8"
)

// Team is the club or one of its rivals. A rival only needs a name.
type Team struct {
	ID        uint64
	FullName  string
	ShortName string
	Shield    string
	IsClub    bool // The club that owns the website. At most one team is
	CreatedAt time.Time
	UpdatedAt time.Time
}

// IsValid performs basic domain validation for the team.
func (t *Team) IsValid() bool {
	return t.FullName != "" && utf8.RuneCountInString(t.FullName) <= 35 && utf8.RuneCountInString(t.ShortName) <= 5
}
