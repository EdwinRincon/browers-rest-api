package model

import "time"

// Goal is a goal noted while its match was in play.
type Goal struct {
	ID       uint64    `gorm:"primaryKey"`
	MatchID  uint64    `gorm:"not null;index"`
	Match    *Match    `gorm:"constraint:OnDelete:CASCADE"`
	TeamID   uint64    `gorm:"not null;index"`
	Team     *Team     `gorm:"constraint:OnDelete:RESTRICT"`
	PlayerID *uint64   `gorm:"index"`
	Player   *Player   `gorm:"constraint:OnDelete:SET NULL"`
	ScoredAt time.Time `gorm:"type:timestamptz;not null"`
}
