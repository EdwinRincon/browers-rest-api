package domain

import "errors"

// Sentinel errors returned by domain services. Compare them with errors.Is.
var (
	ErrRecordNotFound          = errors.New("record not found")
	ErrRecordAlreadyExists     = errors.New("record already exists")
	ErrInvalidData             = errors.New("invalid data")
	ErrInvalidToken            = errors.New("invalid token")
	ErrInvalidID               = errors.New("invalid ID")
	ErrInvalidPaginationParams = errors.New("invalid pagination parameters")
	ErrInvalidRequestFormat    = errors.New("invalid request format")
	ErrInternalServer          = errors.New("internal server error")
	ErrPlayerNotFound          = errors.New("player not found")
	ErrTeamNotFound            = errors.New("team not found")
	ErrSeasonNotFound          = errors.New("season not found")
	ErrMatchNotFound           = errors.New("match not found")
	ErrRecordInUse             = errors.New("other records use this one")
	ErrCurrentSeason           = errors.New("the current season cannot be deleted")
	ErrMatchHasPlayers         = errors.New("the match already has players")
	ErrTooManyStarters         = errors.New("the lineup has too many starters")
	ErrPlayerNotInSquad        = errors.New("a player is not in the squad")
	ErrNotClubMatch            = errors.New("the club does not play the match")
	ErrMVPNotInMatch           = errors.New("the MVP is not in the match")
	ErrInvalidPasskey          = errors.New("invalid passkey")
	ErrInvalidInvitation       = errors.New("invalid invitation")
	ErrLastPasskey             = errors.New("cannot delete the last passkey")
	ErrLastAdmin               = errors.New("cannot remove the last administrator")
)
