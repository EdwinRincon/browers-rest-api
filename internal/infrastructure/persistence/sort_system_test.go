package persistence

import "testing"

func TestBuildOrderClauseUsesOnlyKnownSQL(t *testing.T) {
	const season = "(SELECT year FROM seasons WHERE seasons.id = articles.season_id)"
	for order, want := range map[string]string{
		"asc":                      season + " ASC",
		"DESC":                     season + " DESC",
		"desc; DROP TABLE users--": season + " ASC",
	} {
		_, raw, err := BuildOrderClause(EntityArticle, "season", order)
		if err != nil || raw != want {
			t.Errorf("order %q: got %q, %v; want %q", order, raw, err, want)
		}
	}

	if _, _, err := BuildOrderClause(EntityArticle, "id; DROP TABLE users--", "asc"); err == nil {
		t.Error("unknown sort field was accepted")
	}
}
