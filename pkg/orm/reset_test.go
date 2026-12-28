package orm

import (
	"net/url"
	"os"
	"testing"

	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openTestDB(t *testing.T, dsn string) *gorm.DB {
	t.Helper()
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

// newTestDB returns an empty schema of its own, because packages are tested in parallel.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	const schema = "orm_test"
	admin := openTestDB(t, dsn)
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
	return openTestDB(t, u.String())
}

func TestResetDeletesTheLeagueDataAndKeepsTheAccounts(t *testing.T) {
	db := newTestDB(t)
	for range 2 { // Every start of the API migrates again
		if err := Migrate(db); err != nil {
			t.Fatalf("migrate: %v", err)
		}
	}
	if err := EnsureRoles(db); err != nil {
		t.Fatal(err)
	}
	user := model.User{Name: "Ana", LastName: "Diaz", Username: "ana@example.com", RoleID: 1}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Passkey{ID: "0b7e0f6e-3c1d-4f0e-9a51-2f3f4d0c1a02", UserID: user.ID, CredentialID: []byte("id"), Name: "Phone", Record: []byte("record")}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Team{FullName: "Browers FC"}).Error; err != nil {
		t.Fatal(err)
	}

	if err := resetLeagueData(db); err != nil {
		t.Fatalf("reset: %v", err)
	}
	for table, want := range map[string]int64{"roles": 2, "users": 1, "passkeys": 1, "teams": 0} {
		var got int64
		if err := db.Table(table).Count(&got).Error; err != nil || got != want {
			t.Errorf("%s: %d rows, %v; want %d", table, got, err, want)
		}
	}
}

func TestResetRefusesToRunOutsideDevelopment(t *testing.T) {
	t.Setenv("GIN_MODE", "release")
	if err := ResetLeagueData(); err == nil {
		t.Error("the league data was reset in production")
	}
}
