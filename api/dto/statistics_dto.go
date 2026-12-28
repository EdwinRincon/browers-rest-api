package dto

// PlayerTotals adds up the matches of a player. It is calculated, never stored.
type PlayerTotals struct {
	Matches       uint16 `json:"matches"`
	Starts        uint16 `json:"starts"`
	MinutesPlayed uint32 `json:"minutes_played"`
	Goals         uint16 `json:"goals"`
	Assists       uint16 `json:"assists"`
	Saves         uint16 `json:"saves"`
	YellowCards   uint16 `json:"yellow_cards"`
	RedCards      uint16 `json:"red_cards"`
	MVPCount      uint16 `json:"mvp_count"`
	Rating        *uint8 `json:"rating"` // Average, or null without rated matches
}

// PlayerSeasonStatsResponse holds the totals of a player in one team and season.
type PlayerSeasonStatsResponse struct {
	Player      PlayerShort `json:"player"`
	Team        TeamShort   `json:"team"`
	SquadNumber *uint8      `json:"squad_number"`
	PlayerTotals
}

type StandingResponse struct {
	Rank           uint16    `json:"rank"`
	Team           TeamShort `json:"team"`
	Played         uint16    `json:"played"`
	Wins           uint16    `json:"wins"`
	Draws          uint16    `json:"draws"`
	Losses         uint16    `json:"losses"`
	GoalsFor       uint16    `json:"goals_for"`
	GoalsAgainst   uint16    `json:"goals_against"`
	GoalDifference int       `json:"goal_difference"`
	Points         uint16    `json:"points"`
}
