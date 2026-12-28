package domain

import (
	"strings"
	"testing"
)

func TestTeamOnlyNeedsAName(t *testing.T) {
	for name, tt := range map[string]struct {
		team Team
		want bool
	}{
		"rival with a name":      {Team{FullName: "Real Montaña"}, true},
		"no name":                {Team{ShortName: "MON"}, false},
		"35 letters with accent": {Team{FullName: strings.Repeat("ñ", 35)}, true},
		"36 letters":             {Team{FullName: strings.Repeat("n", 36)}, false},
		"long short name":        {Team{FullName: "Real Montaña", ShortName: "MONTAN"}, false},
	} {
		if got := tt.team.IsValid(); got != tt.want {
			t.Errorf("%s: valid = %t, want %t", name, got, tt.want)
		}
	}
}
