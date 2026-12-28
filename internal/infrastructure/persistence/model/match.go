package model

import "time"

type Match struct {
	ID          uint64    `gorm:"primaryKey"`
	SeasonID    uint64    `gorm:"not null;index:idx_matches_season_kickoff,priority:1"`
	Season      *Season   `gorm:"constraint:OnDelete:RESTRICT"`
	Status      string    `gorm:"type:varchar(11);not null;check:status IN ('scheduled','in_progress','completed','postponed','cancelled')"`
	Kickoff     time.Time `gorm:"type:timestamptz;not null;index:idx_matches_season_kickoff,priority:2"`
	Location    string    `gorm:"type:varchar(35);not null;default:''"`
	HomeTeamID  uint64    `gorm:"not null;index;check:chk_matches_teams,home_team_id <> away_team_id"`
	HomeTeam    *Team     `gorm:"constraint:OnDelete:RESTRICT"`
	AwayTeamID  uint64    `gorm:"not null;index"`
	AwayTeam    *Team     `gorm:"constraint:OnDelete:RESTRICT"`
	HomeGoals   uint8     `gorm:"type:smallint;not null;default:0;check:home_goals >= 0"`
	AwayGoals   uint8     `gorm:"type:smallint;not null;default:0;check:away_goals >= 0"`
	MVPPlayerID *uint64   `gorm:"index"`
	MVPPlayer   *Player   `gorm:"constraint:OnDelete:RESTRICT"`
	CreatedAt   time.Time `gorm:"type:timestamptz;not null;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"type:timestamptz;not null;autoUpdateTime"`
}
