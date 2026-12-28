package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/EdwinRincon/browersfc-api/domain"
)

type subscriptionStore struct {
	domain.PushSubscriptionRepository
	saved   []domain.PushSubscription
	deleted []string
}

func (s *subscriptionStore) Save(_ context.Context, subscription *domain.PushSubscription) error {
	s.saved = append(s.saved, *subscription)
	return nil
}
func (s *subscriptionStore) Delete(_ context.Context, endpoint string) error {
	s.deleted = append(s.deleted, endpoint)
	return nil
}
func (s *subscriptionStore) List(context.Context) ([]domain.PushSubscription, error) {
	return s.saved, nil
}

// sentNotices fails for the endpoints that end in /gone.
type sentNotices struct{ notices chan domain.Notice }

func newSentNotices() *sentNotices { return &sentNotices{notices: make(chan domain.Notice, 10)} }

func (s *sentNotices) PublicKey() string { return "key" }
func (s *sentNotices) Send(_ context.Context, to domain.PushSubscription, notice domain.Notice) error {
	if strings.HasSuffix(to.Endpoint, "/gone") {
		return domain.ErrSubscriptionGone
	}
	s.notices <- notice
	return nil
}

func browser(path string) domain.PushSubscription {
	return domain.PushSubscription{
		Endpoint: "https://fcm.googleapis.com" + path,
		P256dh:   strings.Repeat("A", 87), Auth: strings.Repeat("A", 22),
	}
}

func TestSubscribe(t *testing.T) {
	ctx := context.Background()
	store := &subscriptionStore{}
	sender := newSentNotices()
	notifications := NewNotificationDomainService(store, sender)

	valid, gone, invalid := browser("/a"), browser("/gone"), browser("/a")
	invalid.Endpoint = "https://localhost/a"
	if err := notifications.Subscribe(ctx, &valid); err != nil {
		t.Fatal(err)
	}
	if notice := <-sender.notices; notice.Kind != domain.NoticeWelcome {
		t.Errorf("first notice = %+v", notice)
	}
	if err := notifications.Subscribe(ctx, &gone); !errors.Is(err, domain.ErrSubscriptionGone) {
		t.Errorf("a browser that does not exist: %v", err)
	}
	if err := notifications.Subscribe(ctx, &invalid); !errors.Is(err, domain.ErrInvalidData) {
		t.Errorf("an address of another server: %v", err)
	}
	if len(store.saved) != 1 {
		t.Errorf("saved %d subscriptions, want 1", len(store.saved))
	}

	if err := NewNotificationDomainService(store, nil).Subscribe(ctx, &valid); !errors.Is(err, domain.ErrNotificationsDisabled) {
		t.Errorf("without a key: %v", err)
	}
}
