package dto

// SaveMatchPlayersRequest replaces the lineups of a match, what each player did in it and the MVP.
type SaveMatchPlayersRequest struct {
	Players     []MatchPlayerRequest `json:"players" binding:"required,max=100,dive"`
	MVPPlayerID *uint64              `json:"mvp_player_id"` // One of the players
}

type MatchPlayerRequest struct {
	PlayerID      uint64 `json:"player_id" binding:"required"`
	TeamID        uint64 `json:"team_id" binding:"required"`
	Position      string `json:"position" binding:"required,oneof=por ceni cenm cend lati med latd del deli deld"`
	Starting      bool   `json:"starting"`
	MinutesPlayed uint8  `json:"minutes_played" binding:"lte=120"`
	Goals         uint8  `json:"goals" binding:"lte=99"`
	Assists       uint8  `json:"assists" binding:"lte=99"`
	Saves         uint8  `json:"saves" binding:"lte=99"`
	YellowCards   uint8  `json:"yellow_cards" binding:"lte=2"`
	RedCards      uint8  `json:"red_cards" binding:"lte=1"`
	Rating        *uint8 `json:"rating" binding:"omitempty,lte=100"`
}

type MatchPlayerResponse struct {
	Player        PlayerShort `json:"player"`
	TeamID        uint64      `json:"team_id"`
	Position      string      `json:"position"`
	Starting      bool        `json:"starting"`
	MinutesPlayed uint8       `json:"minutes_played"`
	Goals         uint8       `json:"goals"`
	Assists       uint8       `json:"assists"`
	Saves         uint8       `json:"saves"`
	YellowCards   uint8       `json:"yellow_cards"`
	RedCards      uint8       `json:"red_cards"`
	Rating        *uint8      `json:"rating"`
}
