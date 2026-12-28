package config

import "testing"

func TestInitSecurityConfigEnablesDevelopmentOnlyForDebug(t *testing.T) {
	t.Cleanup(InitSecurityConfig)
	for mode, wantDev := range map[string]bool{"debug": true, "test": false, "release": false, "": false} {
		t.Run("GIN_MODE="+mode, func(t *testing.T) {
			t.Setenv("GIN_MODE", mode)
			InitSecurityConfig()
			if Config.IsDevelopment != wantDev {
				t.Errorf("IsDevelopment = %v, want %v", Config.IsDevelopment, wantDev)
			}
			if Config.CookieConfig.Secure == wantDev {
				t.Errorf("cookie Secure = %v, want %v", Config.CookieConfig.Secure, !wantDev)
			}
		})
	}
}
