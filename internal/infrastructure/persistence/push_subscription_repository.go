package persistence

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
)

// maxPushSubscriptions keeps the browsers of strangers from filling the database.
const maxPushSubscriptions = 1000

// PushSubscriptionRepository implements domain.PushSubscriptionRepository using GORM.
type PushSubscriptionRepository struct {
	db *gorm.DB
}

func NewPushSubscriptionRepository(db *gorm.DB) domain.PushSubscriptionRepository {
	return &PushSubscriptionRepository{db: db}
}

func (r *PushSubscriptionRepository) Save(ctx context.Context, subscription *domain.PushSubscription) error {
	db := r.db.WithContext(ctx)
	var others int64
	err := db.Model(&model.PushSubscription{}).Where("endpoint <> ?", subscription.Endpoint).Count(&others).Error
	if err != nil {
		return fmt.Errorf("count push subscriptions: %w", err)
	}
	if others >= maxPushSubscriptions {
		return domain.ErrTooManySubscriptions
	}

	err = db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "endpoint"}},
		DoUpdates: clause.AssignmentColumns([]string{"p256dh", "auth"}),
	}).Create(&model.PushSubscription{
		Endpoint: subscription.Endpoint, P256dh: subscription.P256dh, Auth: subscription.Auth,
	}).Error
	if err != nil {
		return fmt.Errorf("store push subscription: %w", err)
	}
	return nil
}

func (r *PushSubscriptionRepository) Delete(ctx context.Context, endpoint string) error {
	err := r.db.WithContext(ctx).Where("endpoint = ?", endpoint).Delete(&model.PushSubscription{}).Error
	if err != nil {
		return fmt.Errorf("delete push subscription: %w", err)
	}
	return nil
}

func (r *PushSubscriptionRepository) List(ctx context.Context) ([]domain.PushSubscription, error) {
	var rows []model.PushSubscription
	if err := r.db.WithContext(ctx).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list push subscriptions: %w", err)
	}
	subscriptions := make([]domain.PushSubscription, len(rows))
	for i, row := range rows {
		subscriptions[i] = domain.PushSubscription{Endpoint: row.Endpoint, P256dh: row.P256dh, Auth: row.Auth}
	}
	return subscriptions, nil
}
