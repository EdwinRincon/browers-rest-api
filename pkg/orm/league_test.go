package orm

import (
	"errors"
	"net/url"
	"os"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// oldSchema holds what the previous version created, as far as the migration reads it.
const oldSchema = `
	CREATE TABLE roles (id bigserial PRIMARY KEY, name varchar(20) NOT NULL, description varchar(100), created_at timestamp, updated_at timestamp);
	CREATE UNIQUE INDEX idx_roles_name ON roles (name);
	CREATE TABLE users (id char(36) PRIMARY KEY, name varchar(35) NOT NULL, last_name varchar(35) NOT NULL, username varchar(50) NOT NULL,
		birthdate date, img_profile varchar(255), img_banner varchar(255), role_id bigint, session_version bigint NOT NULL DEFAULT 0,
		created_at timestamp, updated_at timestamp);
	CREATE UNIQUE INDEX idx_users_username ON users (username);
	CREATE TABLE passkeys (id char(36) PRIMARY KEY, user_id char(36) NOT NULL, credential_id bytea NOT NULL, name varchar(50) NOT NULL,
		record bytea NOT NULL, created_at timestamptz, last_used_at timestamptz);
	CREATE INDEX idx_passkeys_user_id ON passkeys (user_id);
	CREATE UNIQUE INDEX idx_passkeys_credential_id ON passkeys (credential_id);
	CREATE TABLE invitations (user_id char(36) PRIMARY KEY, token_hash char(64) NOT NULL, expires_at timestamptz NOT NULL, created_at timestamptz);
	CREATE TABLE auth_challenges (id char(36) PRIMARY KEY, purpose varchar(20) NOT NULL, user_id varchar(36) NOT NULL, session bytea NOT NULL, expires_at timestamptz NOT NULL);
	CREATE TABLE seasons (id bigserial PRIMARY KEY, year smallint NOT NULL);
	CREATE TABLE teams (id bigserial PRIMARY KEY, full_name varchar(35) NOT NULL, next_match_id bigint);
	CREATE TABLE players (id bigserial PRIMARY KEY, nick_name varchar(35) NOT NULL, age smallint);
	CREATE TABLE matches (id bigserial PRIMARY KEY);
	CREATE TABLE articles (id bigserial PRIMARY KEY);
	CREATE TABLE player_teams (id bigserial PRIMARY KEY);
	CREATE TABLE lineups (id bigserial PRIMARY KEY);
	CREATE TABLE player_stats (id bigserial PRIMARY KEY);
	CREATE TABLE team_stats (id bigserial PRIMARY KEY);
	INSERT INTO roles (name, created_at) VALUES ('admin', '2026-01-02 03:04:05');
	INSERT INTO users (id, name, last_name, username, role_id, session_version, created_at)
		VALUES ('0b7e0f6e-3c1d-4f0e-9a51-2f3f4d0c1a01', 'Ana', 'Diaz', 'ana@example.com', 1, 3, '2026-01-02 03:04:05');
	INSERT INTO passkeys (id, user_id, credential_id, name, record) VALUES
		('0b7e0f6e-3c1d-4f0e-9a51-2f3f4d0c1a02', '0b7e0f6e-3c1d-4f0e-9a51-2f3f4d0c1a01', 'credential', 'Phone', 'record');`

func newOldDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	const schema = "orm_test"
	open := func(dsn string) *gorm.DB {
		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
		if err != nil {
			t.Fatalf("open database: %v", err)
		}
		sqlDB, err := db.DB()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = sqlDB.Close() })
		return db
	}
	admin := open(dsn)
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
	db := open(u.String())
	if err := db.Exec(oldSchema).Error; err != nil {
		t.Fatalf("create the old schema: %v", err)
	}
	return db
}

func assertAccountIsIntact(t *testing.T, db *gorm.DB) {
	t.Helper()
	var got struct {
		Username       string
		SessionVersion int
		CreatedAt      time.Time
		Passkeys       int
		IDType         string
	}
	err := db.Raw(`SELECT username, session_version, created_at, pg_typeof(id)::text AS id_type,
		(SELECT COUNT(*) FROM passkeys WHERE user_id = users.id) AS passkeys FROM users`).Scan(&got).Error
	if err != nil {
		t.Fatalf("read the account: %v", err)
	}
	if got.Username != "ana@example.com" || got.SessionVersion != 3 || got.Passkeys != 1 || got.IDType != "uuid" ||
		!got.CreatedAt.Equal(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)) {
		t.Errorf("account = %+v, want the same data with a uuid", got)
	}
}

func TestMigrateReplacesAnEmptyOldSchema(t *testing.T) {
	db := newOldDB(t)
	for range 2 { // The second time there is nothing to do
		if err := Migrate(db); err != nil {
			t.Fatalf("migrate: %v", err)
		}
	}
	if db.Migrator().HasTable("player_teams") || !db.Migrator().HasTable("match_players") {
		t.Error("the league tables are not the new ones")
	}
	assertAccountIsIntact(t, db)
}

func TestMigrateStopsBeforeLosingOldLeagueData(t *testing.T) {
	db := newOldDB(t)
	db.Exec("INSERT INTO players (nick_name) VALUES ('Nick')")
	if err := Migrate(db); !errors.Is(err, errOldLeagueData) {
		t.Fatalf("error = %v, want errOldLeagueData", err)
	}
	var players int64
	if db.Table("players").Count(&players); players != 1 {
		t.Errorf("%d players are left, want 1", players)
	}

	if err := resetLeagueData(db); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if db.Table("players").Count(&players); players != 0 {
		t.Errorf("%d players are left after the reset", players)
	}
	assertAccountIsIntact(t, db)
}

func TestResetRefusesToRunOutsideDevelopment(t *testing.T) {
	t.Setenv("GIN_MODE", "release")
	if err := ResetLeagueData(); err == nil {
		t.Error("the league data was reset in production")
	}
}
