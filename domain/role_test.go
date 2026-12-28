package domain

import "testing"

func TestOnlyAdminAndTeamAreAssignable(t *testing.T) {
	for name, want := range map[string]bool{"admin": true, "team": true, "fan": false, "player": false, "Admin": false, "": false} {
		if got := (&Role{Name: name}).IsAssignable(); got != want {
			t.Errorf("IsAssignable(%q) = %v, want %v", name, got, want)
		}
	}
}
