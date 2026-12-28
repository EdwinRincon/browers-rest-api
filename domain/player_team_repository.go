package domain

import "context"

// PlayerTeamFilter narrows a list of squad places. Empty fields do not filter.
type PlayerTeamFilter struct {
	SeasonID *uint64
	TeamID   *uint64
}

// PlayerTeamRepository defines the interface for squad persistence operations.
type PlayerTeamRepository interface {
	// Create returns ErrRecordAlreadyExists when the player or the number is already in the squad.
	Create(ctx context.Context, playerTeam *PlayerTeam) error
	GetPlayerTeamByID(ctx context.Context, id uint64) (*PlayerTeam, error)
	GetPaginatedPlayerTeams(ctx context.Context, filter PlayerTeamFilter, sort string, order string, page int, pageSize int) ([]PlayerTeam, int64, error)
	UpdatePlayerTeam(ctx context.Context, playerTeam *PlayerTeam) error
	// DeletePlayerTeam returns ErrRecordInUse when the player has played for the team that season.
	DeletePlayerTeam(ctx context.Context, id uint64) error
}
