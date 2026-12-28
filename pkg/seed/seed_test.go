package seed

import "testing"

func TestSeedDatabaseRefusesToRunOutsideDevelopment(t *testing.T) {
	t.Setenv("GIN_MODE", "release")
	t.Setenv("DB_URL_FILE", "")
	err := SeedDatabase()
	if err == nil || err.Error() != "seeding requires GIN_MODE=debug" {
		t.Errorf("error = %v, want a refusal to seed", err)
	}
}
