package domain

import (
	"strings"
	"testing"
	"time"
)

func TestCleanText(t *testing.T) {
	for text, want := range map[string]string{
		"  hola\n\tequipo ":     "hola equipo",
		"a\u202eb\u200bc\x00":   "abc",
		"👨\u200d👩\u200d👧 ¡gol!": "👨\u200d👩\u200d👧 ¡gol!",
		"\xff\xfe":              "",
		"\u200d \u200d":         "",
		strings.Repeat("ñ", 20): strings.Repeat("ñ", 20),
		strings.Repeat("ñ", 21): "",
	} {
		got, valid := CleanText(text, 20)
		if valid != (want != "") || valid && got != want {
			t.Errorf("CleanText(%q) = %q, %v; want %q", text, got, valid, want)
		}
	}
}

func TestIsOnAir(t *testing.T) {
	now := time.Now()
	for _, tt := range []struct {
		status string
		starts time.Duration
		want   bool
	}{
		{"in_progress", 24 * time.Hour, true},
		{"scheduled", 29 * time.Minute, true},
		{"scheduled", 31 * time.Minute, false},
		{"postponed", -2 * time.Hour, true},
		{"scheduled", -4 * time.Hour, false},
		{"completed", 0, false},
		{"cancelled", 0, false},
	} {
		match := &Match{Status: tt.status, Kickoff: now.Add(tt.starts)}
		if got := match.IsOnAir(now); got != tt.want {
			t.Errorf("%s, starts in %s: %v", tt.status, tt.starts, got)
		}
	}
}
