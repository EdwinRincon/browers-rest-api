package seed

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/EdwinRincon/browersfc-api/config"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
	"github.com/EdwinRincon/browersfc-api/pkg/orm"
	"github.com/brianvoe/gofakeit/v7"
	"gorm.io/gorm"
)

// randomN returns a random number in [0, n) for fake data.
func randomN[T int | uint8 | uint16](n T) T {
	return rand.N(n) // #nosec G404 -- fake data needs no secure randomness
}

// randomChance reports true with the given probability.
func randomChance(probability float64) bool {
	return float64(randomN(1000)) < probability*1000
}

// SeedDatabase populates the database with fake data. It refuses to run outside
// development, so that fake accounts never reach the production database.
func SeedDatabase() error {
	if !config.IsDevelopment() {
		return errors.New("seeding requires GIN_MODE=debug")
	}

	// Get database connection
	db, err := orm.GetDBInstance()
	if err != nil {
		return fmt.Errorf("failed to get database connection: %w", err)
	}

	// Initialize gofakeit with a seed for reproducibility
	_ = gofakeit.Seed(42)

	// Create seed data in the correct order to respect dependencies
	roles, err := seedRoles(db)
	if err != nil {
		return fmt.Errorf("failed to seed roles: %w", err)
	}

	users, err := seedUsers(db, roles)
	if err != nil {
		return fmt.Errorf("failed to seed users: %w", err)
	}

	teams, err := seedTeams(db)
	if err != nil {
		return fmt.Errorf("failed to seed teams: %w", err)
	}

	seasons, err := seedSeasons(db)
	if err != nil {
		return fmt.Errorf("failed to seed seasons: %w", err)
	}

	players, err := seedPlayers(db, users)
	if err != nil {
		return fmt.Errorf("failed to seed players: %w", err)
	}

	err = seedPlayerTeams(db, players, teams, seasons)
	if err != nil {
		return fmt.Errorf("failed to seed player teams: %w", err)
	}

	err = seedTeamStats(db, teams, seasons)
	if err != nil {
		return fmt.Errorf("failed to seed team stats: %w", err)
	}

	matches, err := seedMatches(db, teams, seasons, players)
	if err != nil {
		return fmt.Errorf("failed to seed matches: %w", err)
	}

	err = seedLineups(db, players, matches)
	if err != nil {
		return fmt.Errorf("failed to seed lineups: %w", err)
	}

	err = seedArticles(db, seasons)
	if err != nil {
		return fmt.Errorf("failed to seed articles: %w", err)
	}

	err = seedPlayerStats(db, players, matches, seasons)
	if err != nil {
		return fmt.Errorf("failed to seed player stats: %w", err)
	}

	err = updateTeamsNextMatch(db, teams, matches)
	if err != nil {
		return fmt.Errorf("failed to update teams with next match: %w", err)
	}

	return nil
}

// seedRoles creates 5 roles in the database
func seedRoles(db *gorm.DB) ([]model.Role, error) {
	roles := []model.Role{
		{Name: "admin", Description: "Administrator with full access"},
		{Name: "coach", Description: "Team coach with management permissions"},
		{Name: "player", Description: "Registered player"},
		{Name: "referee", Description: "Match official"},
		{Name: "fan", Description: "Regular user with limited access"},
	}

	if err := db.Create(&roles).Error; err != nil {
		return nil, err
	}

	return roles, nil
}

// seedUsers creates 5 users in the database
func seedUsers(db *gorm.DB, roles []model.Role) ([]model.User, error) {
	users := make([]model.User, 5)

	for i := range users {
		birthdate := gofakeit.Date()

		users[i] = model.User{
			ID:         gofakeit.UUID(),
			Name:       gofakeit.FirstName(),
			LastName:   gofakeit.LastName(),
			Username:   gofakeit.Email(),
			Birthdate:  &birthdate,
			ImgProfile: gofakeit.URL(),
			ImgBanner:  gofakeit.URL(),
			RoleID:     roles[i].ID,
		}
	}

	if err := db.Create(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}

// seedTeams creates 5 teams in the database
func seedTeams(db *gorm.DB) ([]model.Team, error) {
	teams := make([]model.Team, 5)

	teamColors := []string{"#FF0000", "#0000FF", "#00FF00", "#FFFF00", "#FF00FF"}
	teamSecondColors := []string{"#FFFFFF", "#000000", "#CCCCCC", "#333333", "#666666"}

	for i := range teams {
		teams[i] = model.Team{
			FullName:       gofakeit.Company(),
			ShortName:      gofakeit.LetterN(3),
			PrimaryColor:   teamColors[i],
			SecondaryColor: teamSecondColors[i],
			Shield:         gofakeit.URL(),
			// NextMatchID will be set after matches are created
		}
	}

	if err := db.Create(&teams).Error; err != nil {
		return nil, err
	}

	return teams, nil
}

// seedSeasons creates 5 seasons in the database
func seedSeasons(db *gorm.DB) ([]model.Season, error) {
	seasons := make([]model.Season, 5)

	currentYear := time.Now().Year()

	for i := range seasons {
		year := currentYear - 4 + i
		startDate := time.Date(year, 8, 1, 0, 0, 0, 0, time.UTC)
		endDate := time.Date(year+1, 5, 31, 0, 0, 0, 0, time.UTC)

		seasons[i] = model.Season{
			Year:      uint16(year), // #nosec G115 -- a calendar year
			StartDate: startDate,
			EndDate:   endDate,
			IsCurrent: i == 4, // The latest season is current
		}
	}

	if err := db.Create(&seasons).Error; err != nil {
		return nil, err
	}

	return seasons, nil
}

// seedPlayers creates 15 players in the database
func seedPlayers(db *gorm.DB, users []model.User) ([]model.Player, error) {
	players := make([]model.Player, 15)
	positions := []string{"por", "ceni", "cenm", "cend", "lati", "med", "latd", "del", "deli", "deld"}
	feet := []string{"L", "R"}

	for i := range players {
		// Assign a user to each player (optional relationship)
		var userID *string
		if i < len(users) {
			userID = &users[i].ID
		}

		summary := gofakeit.Paragraph(3, 5, 10, " ")
		if len(summary) > 1000 {
			summary = summary[:1000]
		}
		players[i] = model.Player{
			NickName:         gofakeit.Username(),
			Height:           160 + randomN[uint16](40), // Height between 160-200 cm
			Country:          gofakeit.CountryAbr(),
			SecondaryCountry: gofakeit.CountryAbr(),
			Foot:             feet[randomN(len(feet))],
			Age:              18 + randomN[uint8](20),
			SquadNumber:      1 + randomN[uint8](99),
			Rating:           50 + randomN[uint8](51),
			Matches:          randomN[uint16](100),
			YCards:           randomN[uint8](10),
			RCards:           randomN[uint8](3),
			Goals:            randomN[uint16](50),
			Assists:          randomN[uint16](30),
			Saves:            randomN[uint16](100),
			Position:         positions[i%len(positions)],
			Injured:          randomChance(0.2), // 20% chance of being injured
			CareerSummary:    summary,
			MVPCount:         randomN[uint8](10),
			UserID:           userID,
		}
	}

	if err := db.Create(&players).Error; err != nil {
		return nil, err
	}

	return players, nil
}

// seedPlayerTeams creates player-team associations
func seedPlayerTeams(db *gorm.DB, players []model.Player, teams []model.Team, seasons []model.Season) error {
	for i := 0; i < 15; i++ {
		playerIndex := i % len(players)
		teamIndex := i % len(teams)
		seasonIndex := i % len(seasons)

		player := players[playerIndex]
		team := teams[teamIndex]
		season := seasons[seasonIndex]

		playerTeam := model.PlayerTeam{
			PlayerID:  player.ID,
			TeamID:    team.ID,
			SeasonID:  season.ID,
			StartDate: time.Now(),
			EndDate:   nil, // Explicitly set EndDate to NULL
		}

		if err := db.Create(&playerTeam).Error; err != nil {
			return fmt.Errorf("failed to create player_team for player %d, team %d, season %d: %w",
				player.ID, team.ID, season.ID, err)
		}
	}

	return nil
}

// seedTeamStats creates team statistics for each team in each season
func seedTeamStats(db *gorm.DB, teams []model.Team, seasons []model.Season) error {
	teamStats := make([]model.TeamStat, 0)

	for _, team := range teams {
		for _, season := range seasons {
			// Generate random stats for each team in each season
			wins := randomN[uint16](15)
			draws := randomN[uint16](10)
			losses := randomN[uint16](15)
			goalsFor := randomN[uint16](60)
			goalsAgainst := randomN[uint16](40)

			teamStats = append(teamStats, model.TeamStat{
				TeamID:       team.ID,
				SeasonID:     season.ID,
				Wins:         wins,
				Draws:        draws,
				Losses:       losses,
				GoalsFor:     goalsFor,
				GoalsAgainst: goalsAgainst,
				Points:       int16(wins*3 + draws), // #nosec G115 -- at most 51
				Rank:         1 + randomN[uint16](10),
			})
		}
	}

	if err := db.Create(&teamStats).Error; err != nil {
		return err
	}

	return nil
}

// seedMatches creates 5 matches in the database
func seedMatches(db *gorm.DB, teams []model.Team, seasons []model.Season, players []model.Player) ([]model.Match, error) {
	matches := make([]model.Match, 5)
	statuses := []string{"scheduled", "in_progress", "completed", "postponed", "cancelled"}
	locations := []string{"Home Stadium", "Away Field", "Central Arena", "Main Stadium", "City Field"}

	currentSeason := seasons[len(seasons)-1]

	for i := range matches {
		// Make sure home and away teams are different
		homeTeamIndex := i % len(teams)
		awayTeamIndex := (i + 1) % len(teams)

		// Random date within the current season
		matchDate := gofakeit.DateRange(currentSeason.StartDate, currentSeason.EndDate)

		// Random kickoff time (HH:MM)
		hour := randomN(12) + 10  // Between 10:00 and 21:00
		minute := randomN(4) * 15 // 00, 15, 30, or 45

		// Combine into full kickoff datetime
		kickoff := time.Date(
			matchDate.Year(),
			matchDate.Month(),
			matchDate.Day(),
			hour,
			minute,
			0, 0,
			time.UTC,
		)

		// For completed matches, set goals
		var homeGoals, awayGoals uint8
		if statuses[i%len(statuses)] == "completed" {
			homeGoals = randomN[uint8](5)
			awayGoals = randomN[uint8](5)
		}

		// Set MVP for completed matches
		var mvpPlayerID *uint64
		if statuses[i%len(statuses)] == "completed" {
			playerID := players[randomN(len(players))].ID
			mvpPlayerID = &playerID
		}

		matches[i] = model.Match{
			Status:      statuses[i%len(statuses)],
			Kickoff:     kickoff,
			Location:    locations[i%len(locations)],
			HomeGoals:   homeGoals,
			AwayGoals:   awayGoals,
			HomeTeamID:  teams[homeTeamIndex].ID,
			AwayTeamID:  teams[awayTeamIndex].ID,
			SeasonID:    currentSeason.ID,
			MVPPlayerID: mvpPlayerID,
		}
	}

	if err := db.Create(&matches).Error; err != nil {
		return nil, err
	}

	return matches, nil
}

// seedLineups creates lineups for matches
func seedLineups(db *gorm.DB, players []model.Player, matches []model.Match) error {
	lineups := make([]model.Lineup, 0)
	positions := []string{"por", "ceni", "cenm", "cend", "lati", "med", "latd", "del", "deli", "deld"}

	// Create 14 lineups
	for i := 0; i < 14; i++ {
		matchIndex := i % len(matches)
		playerIndex := i % len(players)

		lineups = append(lineups, model.Lineup{
			Position: positions[i%len(positions)],
			PlayerID: players[playerIndex].ID,
			MatchID:  matches[matchIndex].ID,
			Starting: randomChance(0.7), // 70% chance of being a starting player
		})
	}

	if err := db.Create(&lineups).Error; err != nil {
		return err
	}

	return nil
}

// seedArticles creates 5 articles in the database
func seedArticles(db *gorm.DB, seasons []model.Season) error {
	articles := make([]model.Article, 5)

	for i := range articles {
		seasonIndex := i % len(seasons)

		articles[i] = model.Article{
			Title:     gofakeit.Sentence(5),
			Content:   gofakeit.Paragraph(5, 10, 15, " "),
			ImgBanner: gofakeit.URL(),
			Date:      gofakeit.DateRange(seasons[seasonIndex].StartDate, seasons[seasonIndex].EndDate),
			SeasonID:  seasons[seasonIndex].ID,
		}
	}

	if err := db.Create(&articles).Error; err != nil {
		return err
	}

	return nil
}

// getCompletedMatches filters for completed matches or returns the first match if none are completed
func getCompletedMatches(matches []model.Match) []model.Match {
	completedMatches := make([]model.Match, 0)

	for _, match := range matches {
		if match.Status == "completed" {
			completedMatches = append(completedMatches, match)
		}
	}

	if len(completedMatches) == 0 && len(matches) > 0 {
		// If no completed matches, use the first match for demonstration purposes
		completedMatches = append(completedMatches, matches[0])
	}

	return completedMatches
}

// getShuffledPlayers returns a randomly shuffled copy of the players slice
func getShuffledPlayers(players []model.Player) []model.Player {
	shuffledPlayers := make([]model.Player, len(players))
	copy(shuffledPlayers, players)

	rand.Shuffle(len(shuffledPlayers), func(i, j int) {
		shuffledPlayers[i], shuffledPlayers[j] = shuffledPlayers[j], shuffledPlayers[i]
	})

	return shuffledPlayers
}

// generatePlayerStat creates a player stat with random but realistic values
func generatePlayerStat(player model.Player, match model.Match, seasonID uint64, isMVP bool) model.PlayerStat {
	positions := []string{"por", "ceni", "cenm", "cend", "lati", "med", "latd", "del", "deli", "deld"}

	// Generate random stats
	goals := randomN[uint8](3)   // 0-2 goals
	assists := randomN[uint8](3) // 0-2 assists
	saves := uint8(0)            // Default 0

	// Adjust stats based on position
	if player.Position == "por" { // If goalkeeper
		saves = randomN[uint8](6) // 0-5 saves
		goals = 0                 // No goals for goalkeepers typically
		assists = 0               // No assists for goalkeepers typically
	}

	// Handle cards
	yellowCards := uint8(0)
	if randomChance(0.2) { // 20% chance of yellow card
		yellowCards = 1
	}

	redCards := uint8(0)
	if randomChance(0.05) { // 5% chance of red card
		redCards = 1
		yellowCards = 0 // If red card, no yellow (direct red)
	}

	// Calculate rating
	rating := 50 + randomN[uint8](51) // 50-100 rating

	// Players with goals/assists/saves tend to have higher ratings
	if goals > 0 || assists > 0 || saves > 3 {
		rating = 75 + randomN[uint8](26) // 75-100 rating
	}

	// MVP should have high rating
	if isMVP {
		rating = 85 + randomN[uint8](16) // 85-100 rating
	}

	// Determine if starting and minutes played
	starting := randomChance(0.8) // 80% chance of starting

	var minutesPlayed uint8
	if starting {
		// Starters typically play between 60-90 minutes
		minutesPlayed = 60 + randomN[uint8](31)

		// If red card, likely played fewer minutes
		if redCards > 0 {
			minutesPlayed = 1 + randomN[uint8](70) // 1-70 minutes
		}
	} else {
		// Substitutes typically play between 1-30 minutes
		minutesPlayed = 1 + randomN[uint8](30)
	}

	// Randomly decide if we want to set a TeamID (for demonstration of the feature)
	var teamID *uint64
	if randomChance(0.5) { // 50% chance of setting team ID
		// Randomly assign either home or away team
		if randomChance(0.5) {
			teamID = &match.HomeTeamID
		} else {
			teamID = &match.AwayTeamID
		}
	}

	return model.PlayerStat{
		PlayerID:      player.ID,
		MatchID:       match.ID,
		SeasonID:      seasonID,
		TeamID:        teamID, // Added TeamID field
		Goals:         goals,
		Assists:       assists,
		Saves:         saves,
		YellowCards:   yellowCards,
		RedCards:      redCards,
		Rating:        rating,
		IsStarting:    starting,
		MinutesPlayed: minutesPlayed,
		IsMVP:         isMVP,
		Position:      positions[randomN(len(positions))], // Random position
	}
}

// updateTeamsNextMatch updates each team with a reference to an upcoming match
func updateTeamsNextMatch(db *gorm.DB, teams []model.Team, matches []model.Match) error {
	// Find matches that are scheduled
	scheduledMatches := make([]model.Match, 0)
	for _, match := range matches {
		if match.Status == "scheduled" {
			scheduledMatches = append(scheduledMatches, match)
		}
	}

	// If no scheduled matches, use any match
	if len(scheduledMatches) == 0 {
		scheduledMatches = matches
	}

	// For each team, assign a NextMatchID
	for i, team := range teams {
		// Pick a match for this team (could be home or away)
		matchIndex := i % len(scheduledMatches)
		match := scheduledMatches[matchIndex]

		// Set NextMatchID
		matchID := match.ID

		// Update the team in the database
		if err := db.Model(&model.Team{}).Where("id = ?", team.ID).Update("next_match_id", matchID).Error; err != nil {
			return fmt.Errorf("failed to update NextMatchID for team %d: %w", team.ID, err)
		}
	}

	return nil
}

// seedPlayerStats creates player statistics for matches
func seedPlayerStats(db *gorm.DB, players []model.Player, matches []model.Match, seasons []model.Season) error {
	// Get completed matches
	completedMatches := getCompletedMatches(matches)
	if len(completedMatches) == 0 {
		return nil // No matches to generate stats for
	}

	playerStats := make([]model.PlayerStat, 0)

	// For each completed match, create stats for some players
	for _, match := range completedMatches {
		// Get shuffled players
		shuffledPlayers := getShuffledPlayers(players)

		// Find the season for this match
		var seasonID uint64
		for _, season := range seasons {
			if season.ID == match.SeasonID {
				seasonID = season.ID
				break
			}
		}

		// Create stats for the selected players
		numPlayersToGenerate := min(15, len(shuffledPlayers))
		for i := 0; i < numPlayersToGenerate; i++ {
			player := shuffledPlayers[i]

			// Determine if player was MVP
			isMVP := false
			if match.MVPPlayerID != nil && *match.MVPPlayerID == player.ID {
				isMVP = true
			}

			// Generate the player stat
			playerStat := generatePlayerStat(player, match, seasonID, isMVP)
			playerStats = append(playerStats, playerStat)
		}
	}

	// Save all player stats to the database
	if err := db.Create(&playerStats).Error; err != nil {
		return fmt.Errorf("failed to create player stats: %w", err)
	}

	return nil
}
