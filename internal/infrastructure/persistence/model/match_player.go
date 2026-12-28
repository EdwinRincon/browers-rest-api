package model

// MatchPlayer is a player in the lineup of a match, with what the player did in it.
type MatchPlayer struct {
	MatchID       uint64  `gorm:"primaryKey;autoIncrement:false"`
	Match         *Match  `gorm:"constraint:OnDelete:CASCADE"`
	PlayerID      uint64  `gorm:"primaryKey;autoIncrement:false;index"`
	Player        *Player `gorm:"constraint:OnDelete:RESTRICT"`
	TeamID        uint64  `gorm:"not null;index"`
	Team          *Team   `gorm:"constraint:OnDelete:RESTRICT"`
	Position      string  `gorm:"type:varchar(4);not null;check:position IN ('por','lati','ceni','cenm','cend','latd','med','deli','del','deld')"`
	Starting      bool    `gorm:"not null"`
	MinutesPlayed uint8   `gorm:"type:smallint;not null;default:0;check:minutes_played BETWEEN 0 AND 120"`
	Goals         uint8   `gorm:"type:smallint;not null;default:0;check:goals >= 0"`
	Assists       uint8   `gorm:"type:smallint;not null;default:0;check:assists >= 0"`
	Saves         uint8   `gorm:"type:smallint;not null;default:0;check:saves >= 0"`
	YellowCards   uint8   `gorm:"type:smallint;not null;default:0;check:yellow_cards BETWEEN 0 AND 2"`
	RedCards      uint8   `gorm:"type:smallint;not null;default:0;check:red_cards BETWEEN 0 AND 1"`
	Rating        *uint8  `gorm:"type:smallint;check:rating BETWEEN 0 AND 100"` // Empty until someone rates the player
}
