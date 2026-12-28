package domain

import "time"

// Role represents a user role in the domain layer.
type Role struct {
	ID          uint64
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Common role names
const (
	RoleAdmin = "admin"
	RoleTeam  = "team"
)

// Roles returns the only roles that an account can have.
func Roles() []Role {
	return []Role{
		{Name: RoleAdmin, Description: "Manages the data and the accounts of the club"},
		{Name: RoleTeam, Description: "Member of the team"},
	}
}

// IsAssignable reports whether an account can have the role. Databases from before the
// passkeys can still hold others.
func (r *Role) IsAssignable() bool {
	return r.Name == RoleAdmin || r.Name == RoleTeam
}
