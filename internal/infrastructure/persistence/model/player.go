package model

import "time"

// Player holds what belongs to the person. The team and the squad number of each season
// are in PlayerTeam, and the totals are calculated from MatchPlayer.
type Player struct {
	ID               uint64     `gorm:"primaryKey"`
	NickName         string     `gorm:"type:varchar(20);not null;uniqueIndex"`
	BirthDate        *time.Time `gorm:"type:date"`
	Height           uint16     `gorm:"type:smallint;not null;check:height BETWEEN 100 AND 220"`
	Country          string     `gorm:"type:varchar(2);not null"`
	SecondaryCountry string     `gorm:"type:varchar(2);not null;default:''"`
	Foot             string     `gorm:"type:varchar(1);not null;check:foot IN ('L','R')"`
	Position         string     `gorm:"type:varchar(4);not null;check:position IN ('por','lati','ceni','cenm','cend','latd','med','deli','del','deld')"`
	Injured          bool       `gorm:"not null;default:false"`
	CareerSummary    string     `gorm:"type:varchar(1000);not null;default:''"`
	CreatedAt        time.Time  `gorm:"type:timestamptz;not null;autoCreateTime"`
	UpdatedAt        time.Time  `gorm:"type:timestamptz;not null;autoUpdateTime"`
}
