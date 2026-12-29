package domain

import "errors"

// Sentinel errors returned by domain services. Compare them with errors.Is.
var (
	ErrRecordNotFound      = errors.New("record not found")
	ErrRecordAlreadyExists = errors.New("record already exists")
	ErrInvalidData         = errors.New("invalid data")
	ErrInvalidToken        = errors.New("invalid token")
	ErrSeasonNotFound      = errors.New("season not found")
	ErrRecordInUse         = errors.New("other records use this one")
	ErrCurrentSeason       = errors.New("the current season cannot be deleted")
	ErrMatchHasPlayers     = errors.New("the match already has players")
	ErrTooManyStarters     = errors.New("the lineup has too many starters")
	ErrPlayerNotInSquad    = errors.New("a player is not in the squad")
	ErrNotClubMatch        = errors.New("the club does not play the match")
	ErrMVPNotInMatch       = errors.New("the MVP is not in the match")
	ErrInvalidPasskey      = errors.New("invalid passkey")
	ErrInvalidInvitation   = errors.New("invalid invitation")
	ErrLastPasskey         = errors.New("cannot delete the last passkey")
	ErrLastAdmin           = errors.New("cannot remove the last administrator")
	ErrMatchNotPending     = errors.New("the match is not waiting to be played")
	ErrMatchNotInPlay      = errors.New("the match is not in play")
	ErrMatchChanged        = errors.New("the match has changed since it was read")
	ErrScoreChanged        = errors.New("the goals have changed since they were read")
	ErrPlayerNotInMatch    = errors.New("the player is not in the lineup")

	ErrNotificationsDisabled = errors.New("notifications are not configured")
	ErrSubscriptionGone      = errors.New("the browser cancelled the subscription")
	ErrTooManySubscriptions  = errors.New("too many subscriptions")

	ErrMatchNotOnAir    = errors.New("the match is not in play nor about to start")
	ErrCamerasDisabled  = errors.New("the cameras are not configured")
	ErrVideoUnavailable = errors.New("the video server does not work")
	ErrTooManyCameras   = errors.New("the match has too many cameras")
	ErrTooManyViewers   = errors.New("too many viewers")
	ErrVideoQuota       = errors.New("the video of the month is used up")
	ErrNotOwner         = errors.New("it belongs to another person")

	ErrChatClosed       = errors.New("the chat is closed")
	ErrChatMuted        = errors.New("the author is muted")
	ErrChatTooFast      = errors.New("the author writes too fast")
	ErrNicknameReserved = errors.New("the nickname is reserved")
)
