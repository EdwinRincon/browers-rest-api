package model

import "time"

// SquadMember is a player in the squad of the club in a season.
type SquadMember struct {
	ID          uint64    `gorm:"primaryKey"`
	SeasonID    uint64    `gorm:"not null;uniqueIndex:idx_squad_members_player,priority:1;uniqueIndex:idx_squad_members_number,priority:1"`
	Season      *Season   `gorm:"constraint:OnDelete:RESTRICT"`
	PlayerID    uint64    `gorm:"not null;index;uniqueIndex:idx_squad_members_player,priority:2"`
	Player      *Player   `gorm:"constraint:OnDelete:RESTRICT"`
	SquadNumber *uint8    `gorm:"type:smallint;check:squad_number BETWEEN 1 AND 99;uniqueIndex:idx_squad_members_number,priority:2"`
	CreatedAt   time.Time `gorm:"type:timestamptz;not null;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"type:timestamptz;not null;autoUpdateTime"`
}
