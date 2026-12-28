package model

import "time"

type Team struct {
	ID        uint64    `gorm:"primaryKey"`
	FullName  string    `gorm:"type:varchar(35);not null;uniqueIndex"`
	ShortName string    `gorm:"type:varchar(5);not null;default:'';uniqueIndex:idx_teams_short_name,where:short_name <> ''"`
	Shield    string    `gorm:"type:varchar(200);not null;default:''"`
	IsClub    bool      `gorm:"not null;default:false;uniqueIndex:idx_teams_one_club,where:is_club"` // The club that owns the website
	CreatedAt time.Time `gorm:"type:timestamptz;not null;autoCreateTime"`
	UpdatedAt time.Time `gorm:"type:timestamptz;not null;autoUpdateTime"`
}
