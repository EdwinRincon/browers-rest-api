package model

import "time"

type Season struct {
	ID        uint64    `gorm:"primaryKey"`
	Year      uint16    `gorm:"type:smallint;not null;uniqueIndex;check:year BETWEEN 1999 AND 2100"`
	StartDate time.Time `gorm:"type:date;not null"`
	EndDate   time.Time `gorm:"type:date;not null;check:end_date > start_date"`
	IsCurrent bool      `gorm:"not null;default:false;uniqueIndex:idx_seasons_one_current,where:is_current"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null;autoCreateTime"`
	UpdatedAt time.Time `gorm:"type:timestamptz;not null;autoUpdateTime"`
}
