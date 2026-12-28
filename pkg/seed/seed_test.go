package seed

import (
	"errors"
	"net/url"
	"os"
	"testing"
	"time"

	persistence "github.com/EdwinRincon/browersfc-api/adapter/persistence"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
	"github.com/EdwinRincon/browersfc-api/pkg/orm"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestSeedDatabaseRefusesToRunOutsideDevelopment(t *testing.T) {
	t.Setenv("GIN_MODE", "release")
	t.Setenv("DB_URL_FILE", "")
	err := SeedDatabase()
	if err == nil || err.Error() != "seeding requires GIN_MODE=debug" {
		t.Errorf("error = %v, want a refusal to seed", err)
	}
}

// newTestDB returns a migrated database in a schema of its own, because the repository
// tests truncate the tables of the public schema and packages are tested in parallel.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	const schema = "seed_test"

	admin := openDB(t, dsn)
	if err := admin.Exec("DROP SCHEMA IF EXISTS " + schema + " CASCADE; CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() { admin.Exec("DROP SCHEMA " + schema + " CASCADE") })

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal("TEST_DATABASE_URL is not a URL")
	}
	query := u.Query()
	query.Set("search_path", schema)
	u.RawQuery = query.Encode()

	db := openDB(t, u.String())
	if err := orm.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func openDB(t *testing.T, dsn string) *gorm.DB {
	t.Helper()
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
	return db
}

// inconsistencies holds queries that count rows which contradict each other.
var inconsistencies = map[string]string{
	"player goals differ from the score": `SELECT COUNT(*) FROM matches m
		CROSS JOIN LATERAL (VALUES (m.home_team_id, m.home_goals), (m.away_team_id, m.away_goals)) side(team_id, goals)
		WHERE m.status = 'completed' AND side.goals <> (SELECT COALESCE(SUM(goals), 0) FROM player_stats ps
			WHERE ps.match_id = m.id AND ps.team_id = side.team_id)`,
	"stats of a player outside the team that season": `SELECT COUNT(*) FROM player_stats ps WHERE NOT EXISTS (
		SELECT 1 FROM player_teams pt WHERE pt.player_id = ps.player_id AND pt.team_id = ps.team_id AND pt.season_id = ps.season_id)`,
	"stats without a lineup": `SELECT COUNT(*) FROM player_stats ps WHERE NOT EXISTS (
		SELECT 1 FROM lineups l WHERE l.player_id = ps.player_id AND l.match_id = ps.match_id
			AND l.position = ps.position AND l.starting = ps.is_starting)`,
	"MVP differs from the stats": `SELECT COUNT(*) FROM matches m WHERE m.status = 'completed' AND NOT EXISTS (
		SELECT 1 FROM player_stats ps WHERE ps.match_id = m.id AND ps.is_mvp AND ps.player_id = m.mvp_player_id)`,
	"player totals differ from the stats": `SELECT COUNT(*) FROM players p WHERE (goals, mvp_count) <> (
		SELECT COALESCE(SUM(ps.goals), 0), COUNT(*) FILTER (WHERE ps.is_mvp) FROM player_stats ps WHERE ps.player_id = p.id)`,
	"standings differ from the matches": `SELECT COUNT(*) FROM team_stats ts WHERE ts.points <> ts.wins * 3 + ts.draws
		OR ts.goals_for <> (SELECT COALESCE(SUM(CASE WHEN m.home_team_id = ts.team_id THEN m.home_goals ELSE m.away_goals END), 0)
			FROM matches m WHERE m.season_id = ts.season_id AND m.status = 'completed' AND ts.team_id IN (m.home_team_id, m.away_team_id))`,
	"kickoff outside its season": `SELECT COUNT(*) FROM matches m JOIN seasons s ON s.id = m.season_id
		WHERE m.kickoff NOT BETWEEN s.start_date AND s.end_date`,
	"next match of another team or not scheduled": `SELECT COUNT(*) FROM teams t LEFT JOIN matches m ON m.id = t.next_match_id
		WHERE m.id IS NULL OR m.status <> 'scheduled' OR t.id NOT IN (m.home_team_id, m.away_team_id)`,
	"account of a player without the player role": `SELECT COUNT(*) FROM players p JOIN users u ON u.id = p.user_id
		JOIN roles r ON r.id = u.role_id WHERE r.name <> 'player'`,
	"pairing played twice in a season": `SELECT COUNT(*) FROM (SELECT 1 FROM matches
		GROUP BY season_id, home_team_id, away_team_id HAVING COUNT(*) > 1) d`,
}

func TestSeedIsConsistentAllYearRound(t *testing.T) {
	db := newTestDB(t)

	for _, now := range []time.Time{
		time.Date(2026, time.December, 28, 15, 0, 0, 0, time.UTC),
		time.Date(2027, time.March, 10, 9, 0, 0, 0, time.UTC),
		time.Date(2027, time.June, 30, 12, 0, 0, 0, time.UTC),
		time.Date(2027, time.July, 1, 0, 10, 0, 0, time.UTC),
		time.Date(2028, time.February, 29, 23, 50, 0, 0, time.UTC),
	} {
		t.Run(now.Format(time.DateOnly), func(t *testing.T) {
			if err := db.Exec(`TRUNCATE roles, seasons, teams, users, articles, players, matches,
				player_teams, team_stats, lineups, player_stats RESTART IDENTITY`).Error; err != nil {
				t.Fatalf("truncate: %v", err)
			}
			if err := seedAt(db, now); err != nil {
				t.Fatalf("seed: %v", err)
			}

			for problem, query := range inconsistencies {
				if n := count(t, db, query); n != 0 {
					t.Errorf("%s: %d rows", problem, n)
				}
			}
			if n := count(t, db, `SELECT COUNT(*) FROM matches WHERE (status = 'scheduled') <> (kickoff > ?)`, now); n != 0 {
				t.Errorf("%d matches have a status that contradicts the kickoff", n)
			}
			if n := count(t, db, `SELECT COUNT(DISTINCT status) FROM matches`); n != 5 {
				t.Errorf("%d match statuses, want all 5", n)
			}
			if n := count(t, db, `SELECT COUNT(*) FROM seasons WHERE is_current AND ? BETWEEN start_date AND end_date`, now); n != 1 {
				t.Errorf("%d current seasons contain today, want 1", n)
			}
			checkDomainRules(t, db)
		})
	}
}

// checkDomainRules checks that the API would accept the seeded records.
func checkDomainRules(t *testing.T, db *gorm.DB) {
	t.Helper()
	validate(t, db, func(m *model.User) bool {
		return persistence.NewUserPersistenceMapper().ModelToDomain(m).IsValid()
	})
	validate(t, db, func(m *model.Team) bool {
		return persistence.NewTeamPersistenceMapper().ModelToDomain(m).IsValid()
	})
	validate(t, db, func(m *model.Season) bool {
		return persistence.NewSeasonPersistenceMapper().ModelToDomain(m).IsValid()
	})
	validate(t, db, func(m *model.Player) bool {
		return persistence.NewPlayerPersistenceMapper().ModelToDomain(m).IsValid()
	})
	validate(t, db, func(m *model.PlayerTeam) bool {
		return persistence.NewPlayerTeamPersistenceMapper().ModelToDomain(m).IsValid()
	})
	validate(t, db, func(m *model.Lineup) bool {
		return persistence.NewLineupPersistenceMapper().ModelToDomain(m).IsValid()
	})
	validate(t, db, func(m *model.PlayerStat) bool {
		return persistence.NewPlayerStatsPersistenceMapper().ModelToDomain(m).IsValid()
	})
}

func validate[T any](t *testing.T, db *gorm.DB, valid func(*T) bool) {
	t.Helper()
	var rows []T
	if err := db.Find(&rows).Error; err != nil {
		t.Fatalf("read %T: %v", rows, err)
	}
	if len(rows) == 0 {
		t.Errorf("no %T were seeded", rows)
	}
	for i := range rows {
		if !valid(&rows[i]) {
			t.Errorf("invalid record: %+v", rows[i])
		}
	}
}

func count(t *testing.T, db *gorm.DB, query string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := db.Raw(query, args...).Scan(&n).Error; err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

func TestSeedRefusesToRunTwice(t *testing.T) {
	db := newTestDB(t)
	now := time.Now().UTC()
	if err := seedAt(db, now); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	if err := seedAt(db, now); !errors.Is(err, ErrAlreadySeeded) {
		t.Errorf("second seed error = %v, want ErrAlreadySeeded", err)
	}
}

func TestSeedKeepsExistingRoles(t *testing.T) {
	db := newTestDB(t)
	fan := model.Role{Name: "fan", Description: "Created earlier"}
	if err := db.Create(&fan).Error; err != nil {
		t.Fatalf("create role: %v", err)
	}
	if err := seedAt(db, time.Now().UTC()); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM users WHERE role_id = ?`, fan.ID); n != 1 {
		t.Errorf("%d users have the existing fan role, want 1", n)
	}
}

func TestSeedRollsBackOnFailure(t *testing.T) {
	db := newTestDB(t)
	// The articles are the last step, so everything else is already inserted
	if err := db.Migrator().DropTable(&model.Article{}); err != nil {
		t.Fatalf("drop articles: %v", err)
	}
	if err := seedAt(db, time.Now().UTC()); err == nil {
		t.Fatal("seeding without an articles table succeeded")
	}
	if n := count(t, db, `SELECT (SELECT COUNT(*) FROM roles) + (SELECT COUNT(*) FROM players)`); n != 0 {
		t.Errorf("%d rows were left behind", n)
	}
}
