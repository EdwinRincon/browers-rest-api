package persistence_test

import (
	"context"
	"fmt"
	"os"
	"slices"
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
		Logger: logger.Default.LogMode(logger.Silent),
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
		squad_members, match_players, passkeys, invitations, auth_challenges, goals, broadcasts, push_subscriptions RESTART IDENTITY`).Error; err != nil {
		t.Fatalf("truncate: %v", err)
	}
	return db
}

func newMatch(kickoff time.Time) *domain.Match {
	return &domain.Match{
		Status: "scheduled", Kickoff: kickoff, Location: "Home Ground",
		HomeGoals: 1, AwayGoals: 2, HomeTeamID: 1, AwayTeamID: 2, SeasonID: 1,
	}
}

// createLeague creates the current season 2030, the teams 1 to 3, the first of which is the
// club, and the players A1 to A4. A1 and A2 are in the squad, with the numbers 1 and 2.
func createLeague(t *testing.T, db *gorm.DB) {
	t.Helper()
	ctx := context.Background()
	if err := persistence.NewSeasonRepository(db).CreateSeason(ctx, newSeason(2030, true)); err != nil {
		t.Fatalf("create season: %v", err)
	}
	for i, name := range []string{"A", "B", "C"} {
		team := &domain.Team{FullName: "Team " + name, IsClub: i == 0}
		if err := persistence.NewTeamRepository(db).CreateTeam(ctx, team); err != nil {
			t.Fatalf("create team: %v", err)
		}
	}
	for number := uint8(1); number <= 4; number++ {
		player := &domain.Player{NickName: fmt.Sprintf("A%d", number), Height: 180, Country: "CO", Foot: "R", Position: "del"}
		if err := persistence.NewPlayerRepository(db).CreatePlayer(ctx, player); err != nil {
			t.Fatalf("create player: %v", err)
		}
		if number > 2 {
			continue
		}
		member := &domain.SquadMember{PlayerID: player.ID, SeasonID: 1, SquadNumber: &number}
		if err := persistence.NewSquadMemberRepository(db).Create(ctx, member); err != nil {
			t.Fatalf("create squad member: %v", err)
		}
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

func TestCreateMatchStoresKickoffInUTC(t *testing.T) {
	db := newTestDB(t)
	createLeague(t, db)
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
	createLeague(t, db)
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
	createLeague(t, db)
	if err := db.Create(&model.Role{Name: domain.RoleTeam}).Error; err != nil {
		t.Fatalf("create role: %v", err)
	}
	ctx := context.Background()

	match := newMatch(time.Now())
	season := newSeason(2025, false)
	article := &domain.Article{Title: "Title", Content: "Content", Date: time.Now(), SeasonID: 1}
	player := &domain.Player{NickName: "Nick", Height: 180, Country: "CO", Foot: "R", Position: "del"}
	user := &domain.User{Name: "Ana", LastName: "Diaz", Username: "ana@example.com", RoleID: 1}

	tests := []struct {
		name   string
		create func() error
		hasID  func() bool
	}{
		{"match", func() error { return persistence.NewMatchRepository(db).CreateMatch(ctx, match) }, func() bool { return match.ID != 0 }},
		{"season", func() error { return persistence.NewSeasonRepository(db).CreateSeason(ctx, season) }, func() bool { return season.ID != 0 }},
		{"article", func() error { return persistence.NewArticleRepository(db).CreateArticle(ctx, article) }, func() bool { return article.ID != 0 }},
		{"player", func() error { return persistence.NewPlayerRepository(db).CreatePlayer(ctx, player) }, func() bool { return player.ID != 0 }},
		{"user", func() error { return persistence.NewUserRepository(db).CreateUser(ctx, user) }, func() bool { return user.ID != "" }},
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
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	first := model.Season{Year: 2024, StartDate: start, EndDate: start.AddDate(0, 10, 0), IsCurrent: true}
	second := model.Season{Year: 2025, StartDate: start, EndDate: start.AddDate(0, 10, 0), IsCurrent: true}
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

func TestAnonymousLoginsCannotFillTheDatabase(t *testing.T) {
	db := newTestDB(t)
	repo := persistence.NewAuthChallengeRepository(db)
	create := func(id int, userID string) string {
		c := &domain.AuthChallenge{
			ID: fmt.Sprintf("00000000-0000-0000-0000-%012d", id), Purpose: domain.ChallengeLogin, UserID: userID,
			Session: []byte("{}"), ExpiresAt: time.Now().Add(time.Minute + time.Duration(id)*time.Millisecond),
		}
		if err := repo.Create(context.Background(), c); err != nil {
			t.Fatal(err)
		}
		return c.ID
	}
	known := create(0, "11111111-1111-1111-1111-111111111111")
	oldest := create(1, "")
	var newest string
	for i := range 1000 {
		newest = create(i+2, "")
	}

	var ids []string
	if err := db.Table("auth_challenges").Pluck("id", &ids).Error; err != nil {
		t.Fatal(err)
	}
	if len(ids) != 1001 || slices.Contains(ids, oldest) || !slices.Contains(ids, known) || !slices.Contains(ids, newest) {
		t.Errorf("%d challenges; want the newest 1000 logins and the operation of the known user", len(ids))
	}
}
