package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// minJWTSecretBytes is the minimum key size for HS256 (RFC 7518, section 3.2).
const minJWTSecretBytes = 32

const minWebsiteSecretBytes = 32

const vapidKeyBytes = 32

// readSecret returns the trimmed content of the file named by an environment
// variable. Reading through os.Root keeps a symbolic link from pointing the
// application at a file outside the secret's own directory.
func readSecret(envVar string) (secret string, err error) {
	path := os.Getenv(envVar)
	if path == "" {
		return "", fmt.Errorf("%s environment variable is not set", envVar)
	}

	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return "", fmt.Errorf("open directory of %s: %w", envVar, err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()

	data, err := root.ReadFile(filepath.Base(path))
	if err != nil {
		return "", fmt.Errorf("read %s: %w", envVar, err)
	}

	secret = strings.TrimSpace(string(data))
	if secret == "" || strings.HasPrefix(secret, "#") {
		return "", fmt.Errorf("the file in %s is empty or still a template", envVar)
	}
	return secret, nil
}

// GetDBURL returns the database connection string.
func GetDBURL() (string, error) {
	return readSecret("DB_URL_FILE")
}

// GetJWTSecret returns the key that signs access tokens. It rejects short keys,
// which can be recovered offline from a single captured token.
func GetJWTSecret() ([]byte, error) {
	secret, err := readSecret("JWT_SECRET_FILE")
	if err != nil {
		return nil, err
	}
	if len(secret) < minJWTSecretBytes {
		return nil, fmt.Errorf("the JWT secret must have at least %d bytes", minJWTSecretBytes)
	}
	return []byte(secret), nil
}

// GetWebsiteSecret returns the secret with which the website proves who it is, or nil if
// there is none: local development does not need it.
func GetWebsiteSecret() ([]byte, error) {
	if os.Getenv("WEBSITE_SECRET_FILE") == "" {
		return nil, nil
	}
	secret, err := readSecret("WEBSITE_SECRET_FILE")
	if err != nil {
		return nil, err
	}
	if len(secret) < minWebsiteSecretBytes {
		return nil, fmt.Errorf("the website secret must have at least %d bytes", minWebsiteSecretBytes)
	}
	return []byte(secret), nil
}

// Cameras identifies the application of the club in Cloudflare Realtime.
type Cameras struct {
	AppID, Secret string
}

// GetCameras returns nil if there is no secret: the API works without cameras.
func GetCameras() (*Cameras, error) {
	if os.Getenv("CLOUDFLARE_REALTIME_SECRET_FILE") == "" {
		return nil, nil
	}
	secret, err := readSecret("CLOUDFLARE_REALTIME_SECRET_FILE")
	if err != nil {
		return nil, err
	}
	appID := os.Getenv("CLOUDFLARE_REALTIME_APP_ID")
	if appID == "" {
		return nil, errors.New("CLOUDFLARE_REALTIME_APP_ID is not set")
	}
	return &Cameras{AppID: appID, Secret: secret}, nil
}

// GetVAPIDPrivateKey returns the key that signs the notifications, or nil if there is none: the
// API works without notifications. Browsers accept only those signed with the key they
// subscribed with, so changing it cancels every subscription.
func GetVAPIDPrivateKey() ([]byte, error) {
	if os.Getenv("VAPID_PRIVATE_KEY_FILE") == "" {
		return nil, nil
	}
	secret, err := readSecret("VAPID_PRIVATE_KEY_FILE")
	if err != nil {
		return nil, err
	}
	key, err := base64.StdEncoding.DecodeString(secret)
	if err != nil || len(key) != vapidKeyBytes {
		return nil, fmt.Errorf("the VAPID private key must be %d random bytes in base64", vapidKeyBytes)
	}
	return key, nil
}
