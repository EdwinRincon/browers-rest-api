package persistence_test

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
	"github.com/EdwinRincon/browersfc-api/pkg/orm"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	migrateOnce sync.Once
	migrateErr  error
)

// newTestDB returns a migrated, empty database. It truncates every table, so
// TEST_DATABASE_URL must point to a disposable database.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:                                   logger.Default.LogMode(logger.Silent),
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get sql.DB: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	migrateOnce.Do(func() { migrateErr = orm.Migrate(db) })
	if migrateErr != nil {
		t.Fatalf("migrate: %v", migrateErr)
	}
	if err := db.Exec(`TRUNCATE roles, seasons, teams, users, articles, players, matches,
		player_teams, team_stats, lineups, player_stats, passkeys, invitations, auth_challenges RESTART IDENTITY`).Error; err != nil {
		t.Fatalf("truncate: %v", err)
	}
	return db
}

func newMatch(kickoff time.Time) *domain.Match {
	return &domain.Match{
		Status: "scheduled", Kickoff: kickoff, Location: "Home Ground",
		HomeGoals: 1, AwayGoals: 2, HomeTeamID: 3, AwayTeamID: 4, SeasonID: 1,
	}
}

func newSeason(year uint16, current bool) *domain.Season {
	start := time.Date(int(year), 1, 1, 0, 0, 0, 0, time.UTC)
	return &domain.Season{Year: year, StartDate: start, EndDate: start.AddDate(0, 10, 0), IsCurrent: current}
}

func currentSeasonIDs(t *testing.T, db *gorm.DB) []uint64 {
	t.Helper()
	var ids []uint64
	if err := db.Model(&model.Season{}).Where("is_current").Pluck("id", &ids).Error; err != nil {
		t.Fatalf("read current seasons: %v", err)
	}
	return ids
}

func TestGetNextMatchByTeamIDReturnsEarliestUpcomingMatch(t *testing.T) {
	db := newTestDB(t)
	repo := persistence.NewMatchRepository(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	past := newMatch(now.Add(-time.Hour))
	past.Location = "past"
	later := newMatch(now.Add(48 * time.Hour))
	later.Location = "later"
	next := newMatch(now.Add(24 * time.Hour))
	next.Location = "next"
	for _, m := range []*domain.Match{past, later, next} {
		if err := repo.CreateMatch(ctx, m); err != nil {
			t.Fatalf("create match: %v", err)
		}
	}

	got, err := repo.GetNextMatchByTeamID(ctx, 3)
	if err != nil {
		t.Fatalf("GetNextMatchByTeamID: %v", err)
	}
	if got == nil || got.Location != "next" {
		t.Fatalf("got %+v, want the match located at \"next\"", got)
	}
}

func TestCreateMatchStoresKickoffInUTC(t *testing.T) {
	db := newTestDB(t)
	repo := persistence.NewMatchRepository(db)
	ctx := context.Background()
	kickoff := time.Date(2030, 5, 1, 20, 0, 0, 0, time.FixedZone("COT", -5*60*60))

	if err := repo.CreateMatch(ctx, newMatch(kickoff)); err != nil {
		t.Fatalf("create match: %v", err)
	}
	got, err := repo.GetMatchByID(ctx, 1)
	if err != nil || got == nil {
		t.Fatalf("get match: %v, %v", got, err)
	}
	if !got.Kickoff.Equal(kickoff) {
		t.Errorf("kickoff = %v, want the same instant as %v", got.Kickoff, kickoff)
	}
}

func TestUpdateMatchPersistsZeroGoals(t *testing.T) {
	db := newTestDB(t)
	repo := persistence.NewMatchRepository(db)
	ctx := context.Background()

	if err := repo.CreateMatch(ctx, newMatch(time.Now())); err != nil {
		t.Fatalf("create match: %v", err)
	}
	match, err := repo.GetMatchByID(ctx, 1)
	if err != nil || match == nil {
		t.Fatalf("get match: %v, %v", match, err)
	}
	createdAt := match.CreatedAt

	match.HomeGoals = 0
	if err := repo.UpdateMatch(ctx, 1, match); err != nil {
		t.Fatalf("update match: %v", err)
	}
	got, err := repo.GetMatchByID(ctx, 1)
	if err != nil || got == nil {
		t.Fatalf("get updated match: %v, %v", got, err)
	}
	if got.HomeGoals != 0 || got.AwayGoals != 2 {
		t.Errorf("score = %d-%d, want 0-2", got.HomeGoals, got.AwayGoals)
	}
	if !got.CreatedAt.Equal(createdAt) {
		t.Errorf("created_at changed from %v to %v", createdAt, got.CreatedAt)
	}
}

func TestCreateReturnsGeneratedID(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()

	match := newMatch(time.Now())
	season := newSeason(2025, false)
	article := &domain.Article{Title: "Title", Content: "Content", Date: time.Now(), SeasonID: 1}
	lineup := &domain.Lineup{Position: "por", PlayerID: 1, MatchID: 1}
	player := &domain.Player{NickName: "Nick", Height: 180, Country: "CO", Foot: "R", Age: 20, SquadNumber: 9, Position: "del"}
	user := &domain.User{Name: "Ana", LastName: "Diaz", Username: "ana@example.com", RoleID: 1}
	playerStat := &domain.PlayerStat{PlayerID: 1, MatchID: 1, SeasonID: 1}
	teamStats := &domain.TeamStats{TeamID: 1, SeasonID: 1}

	tests := []struct {
		name   string
		create func() error
		hasID  func() bool
	}{
		{"match", func() error { return persistence.NewMatchRepository(db).CreateMatch(ctx, match) }, func() bool { return match.ID != 0 }},
		{"season", func() error { return persistence.NewSeasonRepository(db).CreateSeason(ctx, season) }, func() bool { return season.ID != 0 }},
		{"article", func() error { return persistence.NewArticleRepository(db).CreateArticle(ctx, article) }, func() bool { return article.ID != 0 }},
		{"lineup", func() error { return persistence.NewLineupRepository(db).CreateLineup(ctx, lineup) }, func() bool { return lineup.ID != 0 }},
		{"player", func() error { return persistence.NewPlayerRepository(db).CreatePlayer(ctx, player) }, func() bool { return player.ID != 0 }},
		{"user", func() error { return persistence.NewUserRepository(db).CreateUser(ctx, user) }, func() bool { return user.ID != "" }},
		{"player stat", func() error { return persistence.NewPlayerStatsRepository(db).CreatePlayerStat(ctx, playerStat) }, func() bool { return playerStat.ID != 0 }},
		{"team stats", func() error { return persistence.NewTeamStatsRepository(db).CreateTeamStats(ctx, teamStats) }, func() bool { return teamStats.ID != 0 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.create(); err != nil {
				t.Fatalf("create: %v", err)
			}
			if !tt.hasID() {
				t.Error("generated ID was not copied back to the domain entity")
			}
		})
	}
}

func TestSetCurrentSeasonKeepsPreviousSeasonWhenTargetIsMissing(t *testing.T) {
	db := newTestDB(t)
	repo := persistence.NewSeasonRepository(db)
	ctx := context.Background()
	if err := repo.CreateSeason(ctx, newSeason(2024, true)); err != nil {
		t.Fatalf("create season: %v", err)
	}

	if err := repo.SetCurrentSeason(ctx, 999); err == nil {
		t.Fatal("SetCurrentSeason succeeded for a missing season")
	}
	if ids := currentSeasonIDs(t, db); len(ids) != 1 || ids[0] != 1 {
		t.Errorf("current seasons = %v, want [1]", ids)
	}
}

func TestCreateSeasonKeepsPreviousSeasonWhenInsertFails(t *testing.T) {
	db := newTestDB(t)
	repo := persistence.NewSeasonRepository(db)
	ctx := context.Background()
	if err := repo.CreateSeason(ctx, newSeason(2024, true)); err != nil {
		t.Fatalf("create season: %v", err)
	}

	if err := repo.CreateSeason(ctx, newSeason(2024, true)); err == nil {
		t.Fatal("CreateSeason accepted a duplicate year")
	}
	if ids := currentSeasonIDs(t, db); len(ids) != 1 || ids[0] != 1 {
		t.Errorf("current seasons = %v, want [1]", ids)
	}
}

func TestUpdateSeasonKeepsPreviousSeasonWhenUpdateFails(t *testing.T) {
	db := newTestDB(t)
	repo := persistence.NewSeasonRepository(db)
	ctx := context.Background()
	for _, s := range []*domain.Season{newSeason(2024, true), newSeason(2025, false)} {
		if err := repo.CreateSeason(ctx, s); err != nil {
			t.Fatalf("create season: %v", err)
		}
	}

	duplicateYear := newSeason(2024, true)
	duplicateYear.ID = 2
	if err := repo.UpdateSeason(ctx, 2, duplicateYear); err == nil {
		t.Fatal("UpdateSeason accepted a duplicate year")
	}
	if ids := currentSeasonIDs(t, db); len(ids) != 1 || ids[0] != 1 {
		t.Errorf("current seasons = %v, want [1]", ids)
	}
}

func TestSetCurrentSeasonConcurrentCallsLeaveOneCurrentSeason(t *testing.T) {
	db := newTestDB(t)
	repo := persistence.NewSeasonRepository(db)
	ctx := context.Background()
	const seasons = 6
	for i := range seasons {
		if err := repo.CreateSeason(ctx, newSeason(uint16(2020+i), i == 0)); err != nil {
			t.Fatalf("create season: %v", err)
		}
	}

	for range 10 {
		var wg sync.WaitGroup
		for id := uint64(1); id <= seasons; id++ {
			wg.Go(func() {
				if err := repo.SetCurrentSeason(ctx, id); err != nil {
					t.Errorf("SetCurrentSeason(%d): %v", id, err)
				}
			})
		}
		wg.Wait()
		if ids := currentSeasonIDs(t, db); len(ids) != 1 {
			t.Fatalf("current seasons = %v, want exactly one", ids)
		}
	}
}

func TestDatabaseRejectsSecondCurrentSeason(t *testing.T) {
	db := newTestDB(t)
	first := model.Season{Year: 2024, IsCurrent: true}
	second := model.Season{Year: 2025, IsCurrent: true}
	if err := db.Create(&first).Error; err != nil {
		t.Fatalf("create first season: %v", err)
	}
	if err := db.Create(&second).Error; err == nil {
		t.Error("database accepted a second current season")
	}
}

func TestGetSeasonByIDRunsSingleQuery(t *testing.T) {
	db := newTestDB(t)
	repo := persistence.NewSeasonRepository(db)
	ctx := context.Background()
	if err := repo.CreateSeason(ctx, newSeason(2024, false)); err != nil {
		t.Fatalf("create season: %v", err)
	}

	queries := 0
	if err := db.Callback().Query().After("gorm:query").Register("test:count", func(*gorm.DB) { queries++ }); err != nil {
		t.Fatalf("register callback: %v", err)
	}
	season, err := repo.GetSeasonByID(ctx, 1)
	if err != nil || season == nil {
		t.Fatalf("get season: %v, %v", season, err)
	}
	if queries != 1 {
		t.Errorf("GetSeasonByID ran %d queries, want 1", queries)
	}
}

func TestOnlyRevokeSessionsChangesTheSessionVersion(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	role := &model.Role{Name: domain.RoleTeam}
	if err := db.Create(role).Error; err != nil {
		t.Fatalf("create role: %v", err)
	}
	repo := persistence.NewUserRepository(db)
	user := &domain.User{Name: "Ana", LastName: "Diaz", Username: "ana@example.com", RoleID: role.ID}
	if err := repo.CreateUser(ctx, user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	if err := repo.RevokeSessions(ctx, user.ID); err != nil {
		t.Fatalf("RevokeSessions: %v", err)
	}
	// user still holds the version read before the logout
	user.Name = "Anna"
	if err := repo.UpdateUser(ctx, user.ID, user); err != nil {
		t.Fatalf("UpdateUser: %v", err)
	}

	got, err := repo.GetUserByID(ctx, user.ID)
	if err != nil {
		t.Fatalf("GetUserByID: %v", err)
	}
	if got.SessionVersion != 1 || got.Name != "Anna" || got.CreatedAt.IsZero() {
		t.Errorf("version = %d, name = %q, created = %v; want 1, Anna and a creation date", got.SessionVersion, got.Name, got.CreatedAt)
	}
}

func TestPlayerTeamStoresDates(t *testing.T) {
	db := newTestDB(t)
	repo := persistence.NewPlayerTeamRepository(db)
	ctx := context.Background()
	madrid := time.FixedZone("CEST", 2*60*60)
	start := time.Date(2025, 9, 1, 0, 0, 0, 0, madrid)
	end := time.Date(2026, 6, 30, 0, 0, 0, 0, madrid)
	playerTeam := &domain.PlayerTeam{PlayerID: 1, TeamID: 2, SeasonID: 3, StartDate: start, EndDate: &end}

	if err := repo.Create(ctx, playerTeam); err != nil {
		t.Fatalf("create: %v", err)
	}
	assertDates := func(wantStart time.Time, wantEnd *time.Time) {
		t.Helper()
		got, err := repo.GetPlayerTeamByID(ctx, playerTeam.ID)
		if err != nil || got == nil {
			t.Fatalf("get: %v, %v", got, err)
		}
		if !got.StartDate.Equal(wantStart) {
			t.Errorf("start date = %v, want %v", got.StartDate, wantStart)
		}
		if (got.EndDate == nil) != (wantEnd == nil) || (wantEnd != nil && !got.EndDate.Equal(*wantEnd)) {
			t.Errorf("end date = %v, want %v", got.EndDate, wantEnd)
		}
	}
	assertDates(start, &end)

	playerTeam.StartDate = start.AddDate(0, 1, 0)
	playerTeam.EndDate = nil
	if err := repo.UpdatePlayerTeam(ctx, playerTeam); err != nil {
		t.Fatalf("update: %v", err)
	}
	assertDates(start.AddDate(0, 1, 0), nil)
}

func TestPlayerTeamOverlapComparesInstants(t *testing.T) {
	db := newTestDB(t)
	repo := persistence.NewPlayerTeamRepository(db)
	ctx := context.Background()
	end := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	stored := &domain.PlayerTeam{PlayerID: 1, TeamID: 2, SeasonID: 3, StartDate: end.AddDate(0, -3, 0), EndDate: &end}
	if err := repo.Create(ctx, stored); err != nil {
		t.Fatalf("create: %v", err)
	}

	// 01:00 in UTC+2 is one hour before the stored end date
	start := time.Date(2026, 1, 1, 1, 0, 0, 0, time.FixedZone("CEST", 2*60*60))
	overlaps, err := repo.CheckOverlappingDates(ctx, domain.OverlapCheckData{PlayerID: 1, TeamID: 2, SeasonID: 3, StartDate: start})
	if err != nil || !overlaps {
		t.Errorf("overlap = %v, %v; want true", overlaps, err)
	}
	overlaps, err = repo.CheckOverlappingDates(ctx, domain.OverlapCheckData{PlayerID: 1, TeamID: 2, SeasonID: 3, StartDate: end.AddDate(0, 0, 1)})
	if err != nil || overlaps {
		t.Errorf("overlap after the end date = %v, %v; want false", overlaps, err)
	}
}

func TestPlayerStatsIncludeRelationsAndRejectDuplicates(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	player := &domain.Player{NickName: "Nick", Height: 180, Country: "CO", Foot: "R", Age: 20, SquadNumber: 9, Position: "del"}
	if err := persistence.NewPlayerRepository(db).CreatePlayer(ctx, player); err != nil {
		t.Fatalf("create player: %v", err)
	}
	if err := persistence.NewMatchRepository(db).CreateMatch(ctx, newMatch(time.Now())); err != nil {
		t.Fatalf("create match: %v", err)
	}
	if err := persistence.NewSeasonRepository(db).CreateSeason(ctx, newSeason(2025, false)); err != nil {
		t.Fatalf("create season: %v", err)
	}
	repo := persistence.NewPlayerStatsRepository(db)
	newStat := func() *domain.PlayerStat { return &domain.PlayerStat{PlayerID: 1, MatchID: 1, SeasonID: 1} }
	if err := repo.CreatePlayerStat(ctx, newStat()); err != nil {
		t.Fatalf("create player stat: %v", err)
	}

	stats, _, err := repo.GetPaginatedPlayerStats(ctx, "", "", 0, 10)
	if err != nil || len(stats) != 1 {
		t.Fatalf("stats = %v, %v; want one", stats, err)
	}
	got := stats[0]
	if got.Player == nil || got.Player.NickName != "Nick" || got.Match == nil || got.Season == nil || got.Season.Year != 2025 || got.Team != nil {
		t.Errorf("relations = %+v", got)
	}

	if err := repo.CreatePlayerStat(ctx, newStat()); !errors.Is(err, domain.ErrRecordAlreadyExists) {
		t.Errorf("duplicate error = %v, want ErrRecordAlreadyExists", err)
	}
}
