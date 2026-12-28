package domain

import "context"

// PlayerTotals adds up what a player did in the matches in play and completed.
// Nothing here is stored: it is always calculated from the matches.
type PlayerTotals struct {
	Matches       uint16
	Starts        uint16
	MinutesPlayed uint32
	Goals         uint16
	Assists       uint16
	Saves         uint16
	YellowCards   uint16
	RedCards      uint16
	MVPCount      uint16
	Rating        *uint8 // Average of the rated matches
}

// PlayerSeasonStats holds the totals of a player in one team and season.
type PlayerSeasonStats struct {
	Player      Player
	Team        Team
	SquadNumber *uint8
	PlayerTotals
}

// PlayerCareer holds the totals of a player in every team and season.
type PlayerCareer struct {
	SquadNumber *uint8 // In the current season
	PlayerTotals
}

// Standing is the row of a team in the table of a season.
type Standing struct {
	Rank         uint16
	Team         Team
	Played       uint16
	Wins         uint16
	Draws        uint16
	Losses       uint16
	GoalsFor     uint16
	GoalsAgainst uint16
	Points       uint16
}

// PlayerStatsFilter chooses the season and, optionally, the team of the player statistics.
type PlayerStatsFilter struct {
	SeasonID uint64
	TeamID   *uint64
}

// StatisticsRepository calculates the statistics from the matches.
type StatisticsRepository interface {
	// GetStandings orders the teams by points, goal difference and goals scored.
	GetStandings(ctx context.Context, seasonID uint64) ([]Standing, error)
	// GetPlayerStats includes every player of the squads, also those who have not played.
	GetPlayerStats(ctx context.Context, filter PlayerStatsFilter, sort string, order string, page int, pageSize int) ([]PlayerSeasonStats, int64, error)
	GetPlayerCareer(ctx context.Context, playerID uint64) (*PlayerCareer, error)
}
