package model

import "time"

// Broadcast is a camera of a match. It stays after its match or its user is deleted, because the
// time watched counts for the limit of the month.
type Broadcast struct {
	ID             uint64     `gorm:"primaryKey"`
	MatchID        *uint64    `gorm:"index"`
	Match          *Match     `gorm:"constraint:OnDelete:SET NULL"`
	UserID         *string    `gorm:"type:uuid;index"`
	User           *User      `gorm:"constraint:OnDelete:SET NULL"`
	Name           string     `gorm:"type:varchar(30);not null"`
	Session        string     `gorm:"type:varchar(100);not null"`
	VideoTrack     string     `gorm:"type:varchar(16);not null"`
	AudioTrack     string     `gorm:"type:varchar(16);not null"`
	StartedAt      time.Time  `gorm:"type:timestamptz;not null;index"`
	EndedAt        *time.Time `gorm:"type:timestamptz"`
	WatchedSeconds int64      `gorm:"not null;default:0"`
}
