package model

import "time"

type Article struct {
	ID        uint64    `gorm:"primaryKey"`
	Title     string    `gorm:"type:varchar(100);not null;uniqueIndex"`
	Content   string    `gorm:"type:text;not null"`
	ImgBanner string    `gorm:"type:varchar(255);default:null"`
	Date      time.Time `gorm:"type:date;not null;index"`
	SeasonID  uint64    `gorm:"not null;index"`
	Season    *Season   `gorm:"constraint:OnDelete:RESTRICT"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null;autoCreateTime"`
	UpdatedAt time.Time `gorm:"type:timestamptz;not null;autoUpdateTime"`
}
