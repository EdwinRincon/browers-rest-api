package service

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/EdwinRincon/browersfc-api/domain"
)

const (
	announceTimeout = time.Minute
	parallelSends   = 10
)

// NotificationDomainService notifies the browsers that asked for it. Without a sender, there
// are no notifications.
type NotificationDomainService struct {
	subscriptions domain.PushSubscriptionRepository
	sender        domain.PushSender
}

func NewNotificationDomainService(subscriptions domain.PushSubscriptionRepository, sender domain.PushSender) *NotificationDomainService {
	return &NotificationDomainService{subscriptions: subscriptions, sender: sender}
}

// PublicKey returns the key that browsers need to subscribe.
func (s *NotificationDomainService) PublicKey() (string, error) {
	if s.sender == nil {
		return "", domain.ErrNotificationsDisabled
	}
	return s.sender.PublicKey(), nil
}

// Subscribe sends a first notification, which proves that the browser exists, and stores it.
func (s *NotificationDomainService) Subscribe(ctx context.Context, subscription *domain.PushSubscription) error {
	if s.sender == nil {
		return domain.ErrNotificationsDisabled
	}
	if !subscription.IsValid() {
		return domain.ErrInvalidData
	}
	if err := s.sender.Send(ctx, *subscription, domain.Notice{Kind: domain.NoticeWelcome}); err != nil {
		return err
	}
	return s.subscriptions.Save(ctx, subscription)
}

// Unsubscribe needs no permission: only the browser knows its endpoint.
func (s *NotificationDomainService) Unsubscribe(ctx context.Context, endpoint string) error {
	return s.subscriptions.Delete(ctx, endpoint)
}

// Announce notifies every browser in the background.
func (s *NotificationDomainService) Announce(notice domain.Notice) {
	if s.sender == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), announceTimeout)
		defer cancel()
		s.sendToAll(ctx, notice)
	}()
}

func (s *NotificationDomainService) sendToAll(ctx context.Context, notice domain.Notice) {
	subscriptions, err := s.subscriptions.List(ctx)
	if err != nil {
		slog.Error("Failed to read the push subscriptions", "error", err)
		return
	}

	var failed atomic.Int64
	var senders sync.WaitGroup
	slots := make(chan struct{}, parallelSends)
	for _, subscription := range subscriptions {
		slots <- struct{}{}
		senders.Go(func() {
			defer func() { <-slots }()
			err := s.sender.Send(ctx, subscription, notice)
			if errors.Is(err, domain.ErrSubscriptionGone) {
				err = s.subscriptions.Delete(ctx, subscription.Endpoint)
			}
			if err != nil {
				failed.Add(1)
			}
		})
	}
	senders.Wait()
	// The errors can contain the address of a browser, so only their number is logged
	slog.Info("Notifications sent", "kind", notice.Kind, "browsers", len(subscriptions), "failed", failed.Load())
}
