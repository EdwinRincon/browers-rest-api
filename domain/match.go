package domain

import (
	"slices"
	"time"
)

var matchStatuses = []string{"scheduled", "in_progress", "completed", "postponed", "cancelled"}

// IsMatchStatus reports whether a match can have the status.
func IsMatchStatus(status string) bool {
	return slices.Contains(matchStatuses, status)
}

// Match represents the core Match entity in the domain layer.
// This entity contains only business-relevant fields
type Match struct {
	ID          uint64
	Status      string
	Kickoff     time.Time
	Location    string
	HomeGoals   uint8
	AwayGoals   uint8
	HomeTeamID  uint64
	AwayTeamID  uint64
	SeasonID    uint64
	MVPPlayerID *uint64 // One of the players of the match
	CreatedAt   time.Time
	UpdatedAt   time.Time

	// Related entities
	HomeTeam  *Team
	AwayTeam  *Team
	Season    *Season
	MVPPlayer *Player
}

// IsValid performs basic domain validation for the match.
func (m *Match) IsValid() bool {
	return m.HomeTeamID > 0 && m.AwayTeamID > 0 && m.SeasonID > 0 && m.HomeTeamID != m.AwayTeamID
}

// HasTeam reports whether the team plays the match.
func (m *Match) HasTeam(teamID uint64) bool {
	return teamID == m.HomeTeamID || teamID == m.AwayTeamID
}

// ClubID returns the ID of the club when it plays the match, or zero. It needs the teams loaded.
func (m *Match) ClubID() uint64 {
	for _, team := range []*Team{m.HomeTeam, m.AwayTeam} {
		if team != nil && team.IsClub {
			return team.ID
		}
	}
	return 0
}
