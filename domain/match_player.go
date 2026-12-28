package domain

// MaxStarters is the number of players that start a match: the league is seven-a-side.
const MaxStarters = 7

// MatchPlayer is a player of the club in the lineup of a match, with what the player did in it.
type MatchPlayer struct {
	MatchID     uint64
	PlayerID    uint64
	Position    string
	Starting    bool
	Goals       uint8
	Assists     uint8
	Saves       uint8
	YellowCards uint8
	RedCards    uint8
	Rating      *uint8 // Empty until someone rates the player

	// Related entities
	Player *Player
}

// IsValid performs basic domain validation for the player of a match.
func (mp *MatchPlayer) IsValid() bool {
	return mp.PlayerID > 0 &&
		isPosition(mp.Position) &&
		mp.YellowCards <= 2 &&
		mp.RedCards <= 1 &&
		(mp.Rating == nil || *mp.Rating <= 100)
}
