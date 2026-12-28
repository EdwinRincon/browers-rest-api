package model

import "time"

type Team struct {
	ID             uint64    `gorm:"primaryKey"`
	FullName       string    `gorm:"type:varchar(35);not null;uniqueIndex"`
	ShortName      string    `gorm:"type:varchar(5);not null;uniqueIndex"`
	PrimaryColor   string    `gorm:"type:varchar(10);not null"`
	SecondaryColor string    `gorm:"type:varchar(10);not null"`
	Shield         string    `gorm:"type:varchar(200);not null"`
	IsClub         bool      `gorm:"not null;default:false;uniqueIndex:idx_teams_one_club,where:is_club"` // The club that owns the website
	CreatedAt      time.Time `gorm:"type:timestamptz;not null;autoCreateTime"`
	UpdatedAt      time.Time `gorm:"type:timestamptz;not null;autoUpdateTime"`
}
