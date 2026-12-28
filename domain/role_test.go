package domain

import "testing"

func TestIsValidRoleName(t *testing.T) {
	for name, want := range map[string]bool{
		"admin": true, "Team_Lead2": true, "": false, "bad name": false, "año": false, "a-b": false,
	} {
		if got := (&Role{Name: name}).isValidRoleName(); got != want {
			t.Errorf("isValidRoleName(%q) = %v, want %v", name, got, want)
		}
	}
}
