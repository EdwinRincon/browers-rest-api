package domain

import (
	"context"
)

// MatchFilter narrows a list of matches. Empty fields do not filter.
type MatchFilter struct {
	SeasonID *uint64
	TeamID   *uint64 // At home or away
	Status   string
}

// MatchRepository defines the interface for match persistence operations.
// This port belongs in the domain layer
type MatchRepository interface {
	CreateMatch(ctx context.Context, match *Match) error
	GetMatchByID(ctx context.Context, id uint64) (*Match, error)
	GetPaginatedMatches(ctx context.Context, filter MatchFilter, sort string, order string, page int, pageSize int) ([]Match, int64, error)
	GetNextMatchByTeamID(ctx context.Context, teamID uint64) (*Match, error)
	// UpdateMatch does not change the MVP, which SaveMatchPlayers sets.
	UpdateMatch(ctx context.Context, id uint64, match *Match) error
	DeleteMatch(ctx context.Context, id uint64) error

	GetMatchPlayers(ctx context.Context, matchID uint64) ([]MatchPlayer, error)
	// SaveMatchPlayers replaces all the players and the MVP of a match.
	SaveMatchPlayers(ctx context.Context, matchID uint64, players []MatchPlayer, mvpPlayerID *uint64) error
}
