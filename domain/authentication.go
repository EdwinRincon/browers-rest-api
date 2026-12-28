package domain

// TokenClaims is what an access token proves: which user it was issued to, and for
// which version of that user's sessions.
type TokenClaims struct {
	UserID         string
	SessionVersion uint64
}

// AuthenticatedUser is the identity behind a request, with its current role.
type AuthenticatedUser struct {
	ID       string
	Username string
	Role     string
}
