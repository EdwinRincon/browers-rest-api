package config

import "testing"

func TestGetWeb(t *testing.T) {
	tests := map[string]struct {
		mode, origin, domain string
		valid                bool
	}{
		"production":              {"release", "https://browersfc.netlify.app", "browersfc.netlify.app", true},
		"development":             {"debug", "http://localhost:4200", "localhost", true},
		"localhost in production": {"release", "http://localhost:4200", "", false},
		"http in development":     {"debug", "http://browersfc.netlify.app", "", false},
		"trailing slash":          {"release", "https://browersfc.netlify.app/", "", false},
		"credentials":             {"release", "https://user@browersfc.netlify.app", "", false},
		"missing scheme":          {"release", "browersfc.netlify.app", "", false},
		"missing":                 {"release", "", "", false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Setenv("GIN_MODE", tt.mode)
			t.Setenv("WEB_ORIGIN", tt.origin)
			web, err := GetWeb()
			if (err == nil) != tt.valid || web.Domain != tt.domain {
				t.Errorf("GetWeb() = %+v, %v", web, err)
			}
		})
	}
}

func TestInvitationURLKeepsTheTokenInTheFragment(t *testing.T) {
	got := Web{Origin: "https://example.com"}.InvitationURL("secret")
	if got != "https://example.com/invitation#secret" {
		t.Errorf("InvitationURL = %q", got)
	}
}
