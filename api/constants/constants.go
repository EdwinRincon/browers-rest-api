package constants

// User Roles
const (
	RoleAdmin   = "admin"
	RolePlayer  = "player"
	RoleDefault = "fan"
)

// Common error messages
const (
	MsgInvalidID         = "Invalid ID format"
	MsgInvalidTeamID     = "Invalid team ID"
	MsgInvalidPlayerID   = "Invalid player ID"
	MsgInvalidUserID     = "Invalid user ID"
	MsgInvalidRoleData   = "Invalid role data"
	MsgInvalidSeasonData = "Invalid season data"
	MsgInvalidData       = "Invalid data"
	MsgInvalidTeamData   = "Invalid team data"
	MsgInvalidUserData   = "Invalid user data"
	MsgInvalidLineupID   = "Invalid lineup ID format"
	MsgInvalidMatchID    = "Invalid match ID format"
	MsgNotFound          = "Resource not found"
	MsgUnauthorized      = "Unauthorized access"
	MsgForbidden         = "Forbidden access"
	MsgInternalError     = "An unexpected error occurred"
	MsgLineupCreated     = "Lineup created successfully"
	MsgLineupRetrieved   = "Lineup retrieved successfully"
	MsgLineupsRetrieved  = "Lineups retrieved successfully"
	MsgLineupUpdated     = "Lineup updated successfully"

	// Common validation messages
	MsgInvalidIDSimple = "Invalid ID"
)

const APIBasePath = "/api"
