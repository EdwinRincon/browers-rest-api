package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
)

const invitationPath = "/invitation"

// Web describes the website that uses the API. Passkeys only work on its domain.
type Web struct {
	// Origin is the scheme and host, for example https://browersfc.netlify.app
	Origin string
	// Domain is the host without the port. Changing it makes every passkey unusable.
	Domain string
}

// GetWeb reads the website from WEB_ORIGIN.
func GetWeb() (Web, error) {
	value := os.Getenv("WEB_ORIGIN")
	if value == "" {
		return Web{}, errors.New("WEB_ORIGIN environment variable is not set")
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Hostname() == "" || value != parsed.Scheme+"://"+parsed.Host {
		return Web{}, fmt.Errorf("WEB_ORIGIN must be only a scheme and a host, such as https://example.com: %q", value)
	}
	// Browsers allow passkeys without HTTPS only on localhost
	isLocal := parsed.Scheme == "http" && parsed.Hostname() == "localhost" && IsDevelopment()
	if parsed.Scheme != "https" && !isLocal {
		return Web{}, fmt.Errorf("WEB_ORIGIN must use https: %q", value)
	}
	return Web{Origin: value, Domain: parsed.Hostname()}, nil
}

// InvitationURL returns the link for an invitation. The token goes in the fragment, which
// browsers do not send to servers, so it stays out of access logs and referrers.
func (w Web) InvitationURL(token string) string {
	return w.Origin + invitationPath + "#" + token
}
