package persistence

// Query fragments and GORM preload paths shared by the repositories.
const (
	whereID              = "id = ?"
	preloadMatchHomeTeam = "Match.HomeTeam"
	preloadMatchAwayTeam = "Match.AwayTeam"
)
