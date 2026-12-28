package seed

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/EdwinRincon/browersfc-api/config"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
	"github.com/EdwinRincon/browersfc-api/pkg/orm"
	"github.com/brianvoe/gofakeit/v7"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

const (
	randomSeed        = 42
	seasonCount       = 3 // The last one is the current season
	articlesPerSeason = 5
	batchSize         = 500

	statusScheduled  = "scheduled"
	statusInProgress = "in_progress"
	statusCompleted  = "completed"
	statusPostponed  = "postponed"
	statusCancelled  = "cancelled"
)

// The fixture is a double round robin: every pair of teams meets home and away.
// With five teams, one of them rests in each round.
const (
	roundsPerLeg     = 5
	roundsPerSeason  = 2 * roundsPerLeg
	liveRound        = 5 // Round being played now in the current season
	completedMinutes = 90
)

// ErrAlreadySeeded is returned when the database already holds league data.
var ErrAlreadySeeded = errors.New("the database already has league data; empty it before seeding")

// squadPositions holds the position of each squad slot: the starters of a 2-3-1, then the substitutes.
var squadPositions = []string{
	"por", "ceni", "cend", "lati", "med", "latd", "del",
	"por", "cenm", "med", "lati", "latd", "del", "del",
}

const (
	starters     = domain.MaxStarters
	transferSlot = 13 // The player in this slot changes team every season
)

// substitutions maps the slot of each substitute who plays to the starter who leaves.
// The substitute goalkeeper stays on the bench.
var substitutions = map[int]int{9: 4, 13: 6}

// Slots that score and assist. Repeated slots are more likely.
var (
	scorerSlots = []int{6, 6, 6, 3, 3, 5, 5, 4, 4, 13, 9, 1}
	assistSlots = []int{4, 4, 4, 3, 3, 5, 5, 1, 2, 9}
)

// squads holds the index of the player in [season][team][slot].
type squads [][][]int

// SeedDatabase populates the database with fake data. It refuses to run outside
// development, so that fake accounts never reach the production database.
func SeedDatabase() error {
	if !config.IsDevelopment() {
		return errors.New("seeding requires GIN_MODE=debug")
	}

	db, err := orm.GetDBInstance()
	if err != nil {
		return fmt.Errorf("failed to get database connection: %w", err)
	}

	return seedAt(db, time.Now().UTC())
}

// seedAt creates the data as of the given time. It runs in one transaction, so a
// failure leaves the database as it was.
func seedAt(db *gorm.DB, now time.Time) error {
	// The bulk inserts would fill the log with thousands of values
	quiet := db.Session(&gorm.Session{Logger: db.Logger.LogMode(logger.Error), CreateBatchSize: batchSize})

	return quiet.Transaction(func(tx *gorm.DB) error {
		if err := requireNoLeagueData(tx); err != nil {
			return err
		}
		return (&seeder{db: tx, fake: gofakeit.New(randomSeed), now: now}).run()
	})
}

// requireNoLeagueData allows existing roles and users, which the first administrator needs.
func requireNoLeagueData(db *gorm.DB) error {
	for _, table := range []any{&model.Season{}, &model.Team{}, &model.Player{}, &model.Match{}} {
		var count int64
		if err := db.Model(table).Count(&count).Error; err != nil {
			return fmt.Errorf("failed to check existing data: %w", err)
		}
		if count > 0 {
			return ErrAlreadySeeded
		}
	}
	return nil
}

type seeder struct {
	db   *gorm.DB
	fake *gofakeit.Faker
	now  time.Time

	roles   map[string]uint64
	teams   []model.Team
	seasons []model.Season
	players []model.Player
	squads  squads
	matches []model.Match
}

// run creates the data in dependency order.
func (s *seeder) run() error {
	steps := []struct {
		name string
		seed func() error
	}{
		{"roles", s.seedRoles},
		{"teams", s.seedTeams},
		{"seasons", s.seedSeasons},
		{"users", s.seedUsers},
		{"players", s.seedPlayers},
		{"squads", s.seedSquads},
		{"matches", s.seedMatches},
		{"match players", s.seedMatchPlayers},
		{"articles", s.seedArticles},
	}
	for _, step := range steps {
		if err := step.seed(); err != nil {
			return fmt.Errorf("failed to seed %s: %w", step.name, err)
		}
	}
	return nil
}

// chance reports true with the given probability.
func (s *seeder) chance(probability float64) bool {
	return s.fake.Float64Range(0, 1) < probability
}

// between returns a random number in [low, high], which must fit in a uint8.
func (s *seeder) between(low, high int) uint8 {
	return uint8(s.fake.IntRange(low, high)) // #nosec G115 -- callers pass small constants
}

// birthDate returns the birth date of a person between 18 and 35 years old.
func (s *seeder) birthDate() time.Time {
	return s.now.AddDate(-s.fake.IntRange(18, 35), 0, -s.fake.IntRange(0, 364)).Truncate(24 * time.Hour)
}

func (s *seeder) seedRoles() error {
	if err := orm.EnsureRoles(s.db); err != nil {
		return err
	}

	// Read them back, because existing roles keep their ID
	var stored []model.Role
	if err := s.db.Find(&stored).Error; err != nil {
		return err
	}
	s.roles = make(map[string]uint64, len(stored))
	for _, role := range stored {
		s.roles[role.Name] = role.ID
	}
	return nil
}

func (s *seeder) seedTeams() error {
	s.teams = []model.Team{
		{FullName: "Browers FC", ShortName: "BRO", IsClub: true, PrimaryColor: "#C8102E", SecondaryColor: "#FFFFFF"},
		{FullName: "Atlético Ribera", ShortName: "RIB", PrimaryColor: "#0033A0", SecondaryColor: "#FFD100"},
		{FullName: "Deportivo Norte", ShortName: "NOR", PrimaryColor: "#00843D", SecondaryColor: "#FFFFFF"},
		{FullName: "Unión Costera", ShortName: "COS", PrimaryColor: "#FFB81C", SecondaryColor: "#000000"},
		{FullName: "Real Montaña", ShortName: "MON", PrimaryColor: "#582C83", SecondaryColor: "#CCCCCC"},
	}
	for i := range s.teams {
		s.teams[i].Shield = imageURL("shields", strings.ToLower(s.teams[i].ShortName))
	}
	return s.db.Create(&s.teams).Error
}

// seedSeasons creates seasons from July to June, so that one always contains today.
func (s *seeder) seedSeasons() error {
	currentYear := s.now.Year()
	if s.now.Month() < time.July {
		currentYear--
	}

	s.seasons = make([]model.Season, seasonCount)
	for i := range s.seasons {
		year := currentYear - (seasonCount - 1) + i
		s.seasons[i] = model.Season{
			Year:      uint16(year), // #nosec G115 -- a calendar year
			StartDate: time.Date(year, time.July, 1, 0, 0, 0, 0, time.UTC),
			EndDate:   time.Date(year+1, time.June, 30, 0, 0, 0, 0, time.UTC),
			IsCurrent: i == seasonCount-1,
		}
	}
	return s.db.Create(&s.seasons).Error
}

func (s *seeder) seedUsers() error {
	roleNames := []string{domain.RoleAdmin, domain.RoleTeam, domain.RoleTeam, domain.RoleTeam}

	users := make([]model.User, len(roleNames))
	for i, role := range roleNames {
		birthdate := s.birthDate()
		username := fmt.Sprintf("%s%d", role, i+1)
		users[i] = model.User{
			ID:         s.fake.UUID(),
			Name:       s.fake.FirstName(),
			LastName:   s.fake.LastName(),
			Username:   username + "@example.com", // Reserved domain: never a real mailbox
			Birthdate:  &birthdate,
			ImgProfile: imageURL("profiles", username),
			ImgBanner:  imageURL("banners", username),
			RoleID:     s.roles[role],
		}
	}
	// The accounts stay when the league data is reset, so the sample users may already exist
	return s.db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "username"}}, DoNothing: true}).Create(&users).Error
}

// seedPlayers creates a full squad per team.
func (s *seeder) seedPlayers() error {
	feet := []string{"L", "R", "R"}

	s.players = make([]model.Player, 0, len(s.teams)*len(squadPositions))
	for range s.teams {
		for _, position := range squadPositions {
			birthDate := s.birthDate()
			player := model.Player{
				NickName:      truncate(s.fake.Username(), 20),
				Height:        uint16(s.between(165, 200)),
				Country:       s.fake.CountryAbr(),
				Foot:          feet[s.fake.IntRange(0, len(feet)-1)],
				BirthDate:     &birthDate,
				Position:      position,
				Injured:       s.chance(0.1),
				CareerSummary: truncate(s.fake.Paragraph(1), 1000),
			}
			if s.chance(0.3) {
				player.SecondaryCountry = s.fake.CountryAbr()
			}
			s.players = append(s.players, player)
		}
	}
	return s.db.Create(&s.players).Error
}

// seedSquads assigns every player to one team per season.
func (s *seeder) seedSquads() error {
	var playerTeams []model.PlayerTeam

	s.squads = make(squads, len(s.seasons))
	for seasonIndex, season := range s.seasons {
		s.squads[seasonIndex] = make([][]int, len(s.teams))
		for teamIndex, team := range s.teams {
			squad := make([]int, len(squadPositions))
			for slot := range squad {
				owner := teamIndex
				if slot == transferSlot {
					owner = (teamIndex + len(s.seasons) - 1 - seasonIndex) % len(s.teams)
				}
				squad[slot] = owner*len(squadPositions) + slot
				number := uint8(slot + 1) // #nosec G115 -- at most len(squadPositions)
				playerTeams = append(playerTeams, model.PlayerTeam{
					PlayerID:    s.players[squad[slot]].ID,
					TeamID:      team.ID,
					SeasonID:    season.ID,
					SquadNumber: &number,
				})
			}
			s.squads[seasonIndex][teamIndex] = squad
		}
	}
	return s.db.Create(&playerTeams).Error
}

// fixture returns the home and away team indexes of a match. Each round has two.
func fixture(round, game int) (home, away int) {
	resting := round % roundsPerLeg
	home, away = (resting+1)%roundsPerLeg, (resting+4)%roundsPerLeg
	if game == 1 {
		home, away = (resting+3)%roundsPerLeg, (resting+2)%roundsPerLeg
	}
	if round >= roundsPerLeg {
		home, away = away, home
	}
	return home, away
}

func (s *seeder) seedMatches() error {
	locations := []string{"Browers Arena", "Estadio Ribera", "Campo Norte", "Estadio Costero", "La Montaña"}

	for _, season := range s.seasons {
		for round := range roundsPerSeason {
			for game := range 2 {
				home, away := fixture(round, game)
				match := model.Match{
					Status:     matchStatus(season, round, game),
					Kickoff:    s.kickoff(season, round),
					Location:   locations[home],
					HomeTeamID: s.teams[home].ID,
					AwayTeamID: s.teams[away].ID,
					SeasonID:   season.ID,
				}
				if match.Status == statusCompleted {
					match.HomeGoals = s.between(0, 4)
					match.AwayGoals = s.between(0, 3)
				}
				s.matches = append(s.matches, match)
			}
		}
	}
	return s.db.Create(&s.matches).Error
}

// matchStatus covers every status in the current season. Past seasons are complete.
func matchStatus(season model.Season, round, game int) string {
	switch {
	case !season.IsCurrent:
		return statusCompleted
	case round > liveRound:
		return statusScheduled
	case round == liveRound && game == 0:
		return statusInProgress
	case round == liveRound:
		return statusCancelled
	case round == liveRound-1 && game == 1:
		return statusPostponed
	default:
		return statusCompleted
	}
}

// kickoff spreads the rounds over the season. In the current one, the rounds before
// the live one are always in the past and the rounds after it in the future.
func (s *seeder) kickoff(season model.Season, round int) time.Time {
	from, to := season.StartDate, season.EndDate.AddDate(0, 0, 1) // The last day is part of the season
	step, steps := round+1, roundsPerSeason+1

	if season.IsCurrent {
		switch {
		case round == liveRound:
			live := s.now.Add(-45 * time.Minute).Truncate(time.Minute)
			if live.Before(from) {
				return from
			}
			return live
		case round < liveRound:
			to, steps = s.now, liveRound+1
		default:
			from, step, steps = s.now, round-liveRound, roundsPerSeason-liveRound
		}
	}

	exact := from.Add(to.Sub(from) / time.Duration(steps) * time.Duration(step))
	evening := time.Date(exact.Year(), exact.Month(), exact.Day(), 18, 0, 0, 0, time.UTC)
	if evening.After(from) && evening.Before(to) {
		return evening
	}
	return exact.Truncate(time.Second)
}

// seedMatchPlayers creates the lineups of the matches that started, and what each player
// did in the completed ones. Player goals always add up to the score.
func (s *seeder) seedMatchPlayers() error {
	var players []model.MatchPlayer

	for i := range s.matches {
		match := &s.matches[i]
		if match.Status != statusCompleted && match.Status != statusInProgress {
			continue
		}

		first := len(players)
		players = append(players, s.lineup(match, match.HomeTeamID, match.HomeGoals)...)
		players = append(players, s.lineup(match, match.AwayTeamID, match.AwayGoals)...)
		if match.Status == statusCompleted {
			mvp := slices.MaxFunc(players[first:], func(a, b model.MatchPlayer) int {
				return cmp.Compare(ratingOf(a), ratingOf(b))
			})
			if err := s.db.Model(match).Update("mvp_player_id", mvp.PlayerID).Error; err != nil {
				return err
			}
		}
	}
	return s.db.Create(&players).Error
}

func ratingOf(player model.MatchPlayer) uint8 {
	if player.Rating == nil {
		return 0
	}
	return *player.Rating
}

// squad returns the player indexes of a team in a season.
func (s *seeder) squad(seasonID, teamID uint64) []int {
	season := slices.IndexFunc(s.seasons, func(v model.Season) bool { return v.ID == seasonID })
	team := slices.IndexFunc(s.teams, func(v model.Team) bool { return v.ID == teamID })
	return s.squads[season][team]
}

// lineup creates the players of one team in a match. While it is in play, they have no statistics.
func (s *seeder) lineup(match *model.Match, teamID uint64, goals uint8) []model.MatchPlayer {
	squad := s.squad(match.SeasonID, teamID)
	players := make([]model.MatchPlayer, len(squad))
	for slot, playerIndex := range squad {
		players[slot] = model.MatchPlayer{
			MatchID:  match.ID,
			PlayerID: s.players[playerIndex].ID,
			TeamID:   teamID,
			Position: squadPositions[slot],
			Starting: slot < starters,
		}
	}
	if match.Status == statusCompleted {
		s.play(match.ID, players, goals)
	}
	return players
}

// play fills in what the players of one team did in a completed match.
func (s *seeder) play(matchID uint64, players []model.MatchPlayer, goals uint8) {
	for slot := range players[:starters] {
		players[slot].MinutesPlayed = completedMinutes
	}
	for in, out := range substitutions {
		// Derived from the match, because the iteration order of a map is random
		minute := uint8(55 + (matchID*7+uint64(in)*11)%30) // #nosec G115 -- at most 84
		players[out].MinutesPlayed = minute
		players[in].MinutesPlayed = completedMinutes - minute
	}
	players[0].Saves = s.between(0, 6)

	for slot := range players {
		if s.chance(0.12) && players[slot].MinutesPlayed > 0 {
			players[slot].YellowCards = 1
		}
	}
	// A central defender is sent off now and then
	if s.chance(0.05) {
		players[2].RedCards, players[2].YellowCards = 1, 0
		players[2].MinutesPlayed = s.between(30, 89)
	}

	for range goals {
		scorer := scorerSlots[s.fake.IntRange(0, len(scorerSlots)-1)]
		players[scorer].Goals++
		assistant := assistSlots[s.fake.IntRange(0, len(assistSlots)-1)]
		if assistant != scorer && s.chance(0.8) {
			players[assistant].Assists++
		}
	}

	for slot := range players {
		player := &players[slot]
		if player.MinutesPlayed == 0 {
			continue
		}
		rating := s.between(50, 70) + player.Goals*8 + player.Assists*5 + player.Saves*3
		if player.RedCards > 0 {
			rating -= 20
		}
		rating = min(rating, 100)
		player.Rating = &rating
	}
}

// seedArticles writes a report on the last completed matches of each season.
func (s *seeder) seedArticles() error {
	names := make(map[uint64]string, len(s.teams))
	for _, team := range s.teams {
		names[team.ID] = team.FullName
	}

	var articles []model.Article
	for _, season := range s.seasons {
		var completed []model.Match
		for _, match := range s.matches {
			if match.SeasonID == season.ID && match.Status == statusCompleted {
				completed = append(completed, match)
			}
		}
		for _, match := range completed[max(0, len(completed)-articlesPerSeason):] {
			title := fmt.Sprintf("%s %d-%d %s (%d/%02d)", names[match.HomeTeamID], match.HomeGoals,
				match.AwayGoals, names[match.AwayTeamID], season.Year, (season.Year+1)%100)
			articles = append(articles, model.Article{
				Title:     title,
				Content:   s.fake.Paragraph(3),
				ImgBanner: imageURL("articles", fmt.Sprintf("match-%d", match.ID)),
				Date:      match.Kickoff,
				SeasonID:  season.ID,
			})
		}
	}
	return s.db.Create(&articles).Error
}

// imageURL returns a placeholder on a reserved domain.
func imageURL(folder, name string) string {
	return fmt.Sprintf("https://example.com/%s/%s.png", folder, name)
}

// truncate cuts a text to a number of bytes without splitting a character.
func truncate(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	return strings.ToValidUTF8(text[:limit], "")
}
