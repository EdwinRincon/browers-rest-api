package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSecret(t *testing.T, envVar, content string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(envVar, path)
}

func TestGetJWTSecret(t *testing.T) {
	strong := strings.Repeat("k", 32)
	for name, tt := range map[string]struct {
		content string
		wantErr bool
	}{
		"strong":               {strong, false},
		"trailing newline":     {strong + "\n", false},
		"short":                {strong[:31], true},
		"padded with newlines": {strong[:31] + "\n\n", true},
		"empty":                {"", true},
		"template":             {"# replace me with a long random secret", true},
	} {
		t.Run(name, func(t *testing.T) {
			writeSecret(t, "JWT_SECRET_FILE", tt.content)
			got, err := GetJWTSecret()
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, want error %v", err, tt.wantErr)
			}
			if err == nil && string(got) != strong {
				t.Errorf("secret was not trimmed")
			}
		})
	}
}

func TestReadSecretDoesNotFollowLinksOutOfItsDirectory(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("other file"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symbolic links are unavailable: %v", err)
	}
	t.Setenv("DB_URL_FILE", link)
	if _, err := GetDBURL(); err == nil {
		t.Error("secret was read through a link to another directory")
	}
}

func TestGetWebsiteSecret(t *testing.T) {
	t.Setenv("WEBSITE_SECRET_FILE", "")
	if secret, err := GetWebsiteSecret(); secret != nil || err != nil {
		t.Errorf("without a file = %q, %v; want none", secret, err)
	}
	writeSecret(t, "WEBSITE_SECRET_FILE", strings.Repeat("k", 32)+"\n")
	if secret, err := GetWebsiteSecret(); len(secret) != 32 || err != nil {
		t.Errorf("valid secret = %d bytes, %v; want 32", len(secret), err)
	}
	writeSecret(t, "WEBSITE_SECRET_FILE", "short")
	if _, err := GetWebsiteSecret(); err == nil {
		t.Error("a short secret was accepted")
	}
}

func TestGetVAPIDPrivateKey(t *testing.T) {
	t.Setenv("VAPID_PRIVATE_KEY_FILE", "")
	if key, err := GetVAPIDPrivateKey(); key != nil || err != nil {
		t.Errorf("without a file = %d bytes, %v; want none", len(key), err)
	}
	for content, valid := range map[string]bool{
		strings.Repeat("A", 43) + "=\n": true, // 32 bytes
		strings.Repeat("A", 40):         false,
		strings.Repeat("?", 44):         false,
	} {
		writeSecret(t, "VAPID_PRIVATE_KEY_FILE", content)
		if key, err := GetVAPIDPrivateKey(); (err == nil) != valid || valid && len(key) != 32 {
			t.Errorf("%q = %d bytes, %v; want valid %t", content, len(key), err, valid)
		}
	}
}
