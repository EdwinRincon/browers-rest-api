// Package push sends notifications to the browsers with Web Push.
package push

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/SherClockHolmes/webpush-go"

	"github.com/EdwinRincon/browersfc-api/domain"
)

const (
	sendTimeout = 5 * time.Second
	// ttlSeconds is how long a service keeps a notification for a phone that is offline.
	ttlSeconds = 15 * 60
)

// Sender implements domain.PushSender.
type Sender struct {
	client                *http.Client
	contact               string
	publicKey, privateKey string
}

// NewSender creates a sender from a P-256 private key. The contact is a https URL with which
// the push services can find who sends the notifications.
func NewSender(privateKey []byte, contact string) (*Sender, error) {
	key, err := ecdh.P256().NewPrivateKey(privateKey)
	if err != nil {
		return nil, fmt.Errorf("read the VAPID key: %w", err)
	}
	return &Sender{
		client: &http.Client{
			Timeout: sendTimeout,
			// A redirect could lead to a server that is not a push service
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		contact:    contact,
		publicKey:  base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()),
		privateKey: base64.RawURLEncoding.EncodeToString(privateKey),
	}, nil
}

func (s *Sender) PublicKey() string { return s.publicKey }

// message is what the service worker of the website receives.
type message struct {
	Kind      domain.NoticeKind `json:"kind"`
	MatchID   uint64            `json:"match_id,omitempty"`
	HomeTeam  string            `json:"home_team,omitempty"`
	AwayTeam  string            `json:"away_team,omitempty"`
	HomeGoals uint8             `json:"home_goals"`
	AwayGoals uint8             `json:"away_goals"`
	Scorer    string            `json:"scorer,omitempty"`
}

func (s *Sender) Send(ctx context.Context, subscription domain.PushSubscription, notice domain.Notice) error {
	body, err := json.Marshal(message(notice))
	if err != nil {
		return fmt.Errorf("encode the notification: %w", err)
	}

	response, err := webpush.SendNotificationWithContext(ctx, body, &webpush.Subscription{
		Endpoint: subscription.Endpoint,
		Keys:     webpush.Keys{P256dh: subscription.P256dh, Auth: subscription.Auth},
	}, &webpush.Options{
		HTTPClient:      s.client,
		Subscriber:      s.contact,
		TTL:             ttlSeconds,
		Urgency:         webpush.UrgencyHigh,
		VAPIDPublicKey:  s.publicKey,
		VAPIDPrivateKey: s.privateKey,
	})
	if err != nil {
		// The original error contains the endpoint, which must not reach the logs
		return errors.New("the push service did not answer")
	}
	defer func() { _ = response.Body.Close() }()

	switch {
	case response.StatusCode == http.StatusNotFound, response.StatusCode == http.StatusGone:
		return domain.ErrSubscriptionGone
	case response.StatusCode >= http.StatusMultipleChoices:
		return fmt.Errorf("the push service answered %d", response.StatusCode)
	default:
		return nil
	}
}
