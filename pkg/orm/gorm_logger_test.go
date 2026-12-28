package orm

import (
	"context"
	"testing"
)

func TestQueryValuesAreLoggedOnlyInDevelopment(t *testing.T) {
	const sql = "SELECT * FROM users WHERE username = $1"
	for mode, wantParams := range map[string]int{"release": 0, "debug": 1} {
		t.Setenv("GIN_MODE", mode)
		gotSQL, params := NewContextAwareGormLogger().ParamsFilter(context.Background(), sql, "ana@example.com")
		if gotSQL != sql || len(params) != wantParams {
			t.Errorf("GIN_MODE=%s: got %q with %d values, want %d values", mode, gotSQL, len(params), wantParams)
		}
	}
}
