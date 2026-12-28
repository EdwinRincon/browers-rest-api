package domain

import (
	"context"
	"encoding/base64"
	"net/url"
	"slices"
	"strings"
)

const maxEndpointLength = 1000

// The addresses come from anyone, and the server sends requests to them. Only the services of
// the browsers are accepted, so that nobody can point the server at another machine.
var (
	pushHosts        = []string{"fcm.googleapis.com", "updates.push.services.mozilla.com", "web.push.apple.com"}
	pushHostSuffixes = []string{".push.services.mozilla.com", ".push.apple.com", ".notify.windows.com"}
)

// PushSubscription is a browser that wants notifications. It says nothing about its owner.
type PushSubscription struct {
	Endpoint string // Address, at the service of the browser, that delivers the notifications
	P256dh   string // Public key of the browser
	Auth     string // Secret shared with the browser
}

// IsValid checks that the subscription can only reach the push service of a browser.
func (s *PushSubscription) IsValid() bool {
	if len(s.Endpoint) > maxEndpointLength || !hasBytes(s.P256dh, 65) || !hasBytes(s.Auth, 16) {
		return false
	}
	endpoint, err := url.Parse(s.Endpoint)
	if err != nil || endpoint.Scheme != "https" || endpoint.User != nil {
		return false
	}
	// Host includes the port, so an address with one is not in the list
	return slices.Contains(pushHosts, endpoint.Host) ||
		slices.ContainsFunc(pushHostSuffixes, func(suffix string) bool { return strings.HasSuffix(endpoint.Host, suffix) })
}

func hasBytes(encoded string, size int) bool {
	decoded, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(encoded, "="))
	return err == nil && len(decoded) == size
}

// NoticeKind is what a notification tells.
type NoticeKind string

const (
	NoticeWelcome    NoticeKind = "welcome" // Confirms a new subscription
	NoticeStart      NoticeKind = "start"
	NoticeGoal       NoticeKind = "goal"
	NoticeCorrection NoticeKind = "correction" // A goal was noted by mistake
	NoticeEnd        NoticeKind = "end"
)

// Notice is the content of a notification. The website writes its text.
type Notice struct {
	Kind      NoticeKind
	MatchID   uint64
	HomeTeam  string
	AwayTeam  string
	HomeGoals uint8
	AwayGoals uint8
	Scorer    string
}

// PushSubscriptionRepository stores the browsers that want notifications.
type PushSubscriptionRepository interface {
	// Save stores the subscription, or updates the one with the same endpoint. It returns
	// ErrTooManySubscriptions when there is no room for a new one.
	Save(ctx context.Context, subscription *PushSubscription) error
	Delete(ctx context.Context, endpoint string) error
	List(ctx context.Context) ([]PushSubscription, error)
}

// PushSender delivers a notice to one browser.
type PushSender interface {
	// PublicKey is what browsers need to subscribe.
	PublicKey() string
	// Send returns ErrSubscriptionGone when the browser no longer wants notifications.
	Send(ctx context.Context, subscription PushSubscription, notice Notice) error
}
