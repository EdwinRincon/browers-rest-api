package domain

import "context"

// SquadMemberRepository defines the interface for squad persistence operations.
type SquadMemberRepository interface {
	// Create returns ErrRecordAlreadyExists when the player or the number is already in the squad.
	Create(ctx context.Context, squadMember *SquadMember) error
	GetSquadMemberByID(ctx context.Context, id uint64) (*SquadMember, error)
	// GetPaginatedSquadMembers returns every season when seasonID is nil.
	GetPaginatedSquadMembers(ctx context.Context, seasonID *uint64, sort string, order string, page int, pageSize int) ([]SquadMember, int64, error)
	UpdateSquadMember(ctx context.Context, squadMember *SquadMember) error
	// DeleteSquadMember returns ErrRecordInUse when the player has played that season.
	DeleteSquadMember(ctx context.Context, id uint64) error
}
