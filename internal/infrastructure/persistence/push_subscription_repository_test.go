package persistence_test

import (
	"context"
	"testing"

	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence"
)

func TestPushSubscriptions(t *testing.T) {
	repo := persistence.NewPushSubscriptionRepository(newTestDB(t))
	ctx := context.Background()
	for _, auth := range []string{"old", "new"} {
		if err := repo.Save(ctx, &domain.PushSubscription{Endpoint: "a", P256dh: "key", Auth: auth}); err != nil {
			t.Fatal(err)
		}
	}
	saved, err := repo.List(ctx)
	if err != nil || len(saved) != 1 || saved[0].Auth != "new" {
		t.Errorf("subscriptions = %+v, %v; want one, updated", saved, err)
	}
	if err := repo.Delete(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if saved, _ := repo.List(ctx); len(saved) != 0 {
		t.Error("the subscription was not deleted")
	}
}
