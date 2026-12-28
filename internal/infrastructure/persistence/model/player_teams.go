package model

import "time"

// PlayerTeam is a place in the squad of a team in a season. A player who changes team
// during a season has one row per team.
type PlayerTeam struct {
	ID          uint64    `gorm:"primaryKey"`
	SeasonID    uint64    `gorm:"not null;uniqueIndex:idx_player_teams_player,priority:1;uniqueIndex:idx_player_teams_number,priority:1"`
	Season      *Season   `gorm:"constraint:OnDelete:RESTRICT"`
	TeamID      uint64    `gorm:"not null;uniqueIndex:idx_player_teams_player,priority:2;uniqueIndex:idx_player_teams_number,priority:2"`
	Team        *Team     `gorm:"constraint:OnDelete:RESTRICT"`
	PlayerID    uint64    `gorm:"not null;index;uniqueIndex:idx_player_teams_player,priority:3"`
	Player      *Player   `gorm:"constraint:OnDelete:RESTRICT"`
	SquadNumber *uint8    `gorm:"type:smallint;check:squad_number BETWEEN 1 AND 99;uniqueIndex:idx_player_teams_number,priority:3"`
	CreatedAt   time.Time `gorm:"type:timestamptz;not null;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"type:timestamptz;not null;autoUpdateTime"`
}
