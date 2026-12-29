package handler

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/helper"
	"github.com/gin-gonic/gin"
)

const (
	defaultPageSize = 10
	maxPageSize     = 200
	maxPage         = 1_000_000

	// idBits is the size of the positive IDs that the database can hold.
	idBits = 63
)

// listParams holds the sorting and the page of a list request.
type listParams struct {
	sort, order    string
	page, pageSize int
}

// readListParams replaces what is missing or invalid with the default values.
func readListParams(c *gin.Context, defaultSort, defaultOrder string, maxSize int) listParams {
	params := listParams{sort: c.DefaultQuery("sort", defaultSort), order: c.DefaultQuery("order", defaultOrder)}
	params.page, _ = strconv.Atoi(c.Query("page"))
	params.pageSize, _ = strconv.Atoi(c.Query("pageSize"))

	if params.page < 0 || params.page > maxPage {
		params.page = 0
	}
	if params.pageSize < 1 || params.pageSize > maxSize {
		params.pageSize = defaultPageSize
	}
	if params.order != "asc" && params.order != "desc" {
		params.order = defaultOrder
	}
	return params
}

// readID reads the ID in the path. It answers the request and returns false if it is invalid.
func readID(c *gin.Context, resource string) (uint64, bool) {
	return readPathID(c, "id", resource)
}

func readPathID(c *gin.Context, name, resource string) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param(name), 10, idBits)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewBadRequestError(name, "Invalid "+resource+" ID"))
		return 0, false
	}
	return id, true
}

// readFilterID reads an optional ID in the query. It answers the request and returns false
// if it is invalid, because ignoring a filter would show other data.
func readFilterID(c *gin.Context, name string) (*uint64, bool) {
	text := c.Query(name)
	if text == "" {
		return nil, true
	}
	id, err := strconv.ParseUint(text, 10, idBits)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewBadRequestError(name, "Invalid ID"))
		return nil, false
	}
	return &id, true
}

// writeDomainError answers with the error of a domain service.
func writeDomainError(c *gin.Context, err error, resource string) {
	helper.WriteErrorResponse(c, domainError(err, resource))
}

// writeListError answers a failed list, where the sort field is the only data that can be invalid.
func writeListError(c *gin.Context, err error) {
	if errors.Is(err, domain.ErrInvalidData) {
		helper.WriteErrorResponse(c, helper.NewBadRequestError("sort", "Invalid sort field"))
		return
	}
	helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
}

func domainError(err error, resource string) *helper.AppError {
	switch {
	case errors.Is(err, domain.ErrRecordNotFound):
		return helper.NewNotFoundError(resource)
	case errors.Is(err, domain.ErrSeasonNotFound):
		return helper.NewNotFoundError("season")
	case errors.Is(err, domain.ErrInvalidData):
		return helper.NewBadRequestError("body", "Invalid "+resource+" data")
	case errors.Is(err, domain.ErrRecordAlreadyExists):
		return helper.NewConflictError(resource, "The "+resource+" repeats a value that must be unique")
	case errors.Is(err, domain.ErrRecordInUse):
		return helper.NewRuleConflictError(helper.ReasonRecordInUse, "Other records use this "+resource)
	case errors.Is(err, domain.ErrCurrentSeason):
		return helper.NewRuleConflictError(helper.ReasonCurrentSeason, "The current season cannot be deleted")
	case errors.Is(err, domain.ErrMatchHasPlayers):
		return helper.NewRuleConflictError(helper.ReasonMatchHasPlayers, "Remove the players before changing the season or taking the club out of the match")
	case errors.Is(err, domain.ErrTooManyStarters):
		return helper.NewRuleConflictError(helper.ReasonTooManyStarters, fmt.Sprintf("The lineup has more than %d starters", domain.MaxStarters))
	case errors.Is(err, domain.ErrPlayerNotInSquad):
		return helper.NewRuleConflictError(helper.ReasonPlayerNotInSquad, "A player is not in the squad of the season")
	case errors.Is(err, domain.ErrNotClubMatch):
		return helper.NewRuleConflictError(helper.ReasonNotClubMatch, "Only the matches of the club have a lineup")
	case errors.Is(err, domain.ErrMVPNotInMatch):
		return helper.NewRuleConflictError(helper.ReasonMVPNotInMatch, "The MVP is not in the match")
	case errors.Is(err, domain.ErrMatchNotPending):
		return helper.NewRuleConflictError(helper.ReasonMatchNotPending, "The match has already been played or was cancelled")
	case errors.Is(err, domain.ErrMatchNotInPlay):
		return helper.NewRuleConflictError(helper.ReasonMatchNotInPlay, "The match is not in play")
	case errors.Is(err, domain.ErrMatchChanged):
		return helper.NewRuleConflictError(helper.ReasonMatchChanged, "The match has changed since it was read")
	case errors.Is(err, domain.ErrScoreChanged):
		return helper.NewRuleConflictError(helper.ReasonScoreChanged, "The goals have changed since they were read")
	case errors.Is(err, domain.ErrPlayerNotInMatch):
		return helper.NewRuleConflictError(helper.ReasonPlayerNotInMatch, "The player is not in the lineup of the match")
	case errors.Is(err, domain.ErrMatchNotOnAir):
		return helper.NewRuleConflictError(helper.ReasonMatchNotOnAir, "The match is not in play nor about to start")
	case errors.Is(err, domain.ErrTooManyCameras):
		return helper.NewRuleConflictError(helper.ReasonTooManyCameras, fmt.Sprintf("The match already has %d cameras", domain.MaxCameras))
	case errors.Is(err, domain.ErrTooManyViewers):
		return helper.NewRuleConflictError(helper.ReasonTooManyViewers, "There is no room for more viewers")
	case errors.Is(err, domain.ErrVideoQuota):
		return helper.NewRuleConflictError(helper.ReasonVideoQuota, "The video of this month is used up")
	case errors.Is(err, domain.ErrChatClosed):
		return helper.NewRuleConflictError(helper.ReasonChatClosed, "The chat is only for reading")
	case errors.Is(err, domain.ErrChatMuted):
		return helper.NewRuleConflictError(helper.ReasonChatMuted, "An administrator muted this author")
	case errors.Is(err, domain.ErrChatTooFast):
		return helper.NewRuleConflictError(helper.ReasonChatTooFast, "Wait before writing again")
	case errors.Is(err, domain.ErrNicknameReserved):
		return helper.NewRuleConflictError(helper.ReasonNicknameReserved, "The nickname looks like somebody of the club")
	case errors.Is(err, domain.ErrNotOwner):
		return helper.NewForbiddenError("It belongs to another person")
	case errors.Is(err, domain.ErrCamerasDisabled):
		return helper.NewUnavailableError(helper.ReasonCamerasDisabled, "The cameras are not configured")
	case errors.Is(err, domain.ErrVideoUnavailable):
		return helper.NewUnavailableError(helper.ReasonVideoUnavailable, "The video server does not work")
	default:
		return helper.NewInternalServerError(err)
	}
}
