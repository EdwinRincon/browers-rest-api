package model

import "time"

// PushSubscription is a browser that wants notifications.
type PushSubscription struct {
	Endpoint  string    `gorm:"type:varchar(1000);primaryKey"`
	P256dh    string    `gorm:"column:p256dh;type:varchar(90);not null"`
	Auth      string    `gorm:"type:varchar(30);not null"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null;autoCreateTime"`
}
