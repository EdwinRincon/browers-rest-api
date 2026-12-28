package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	httpMapper "github.com/EdwinRincon/browersfc-api/adapter/http"
	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/helper"
	"github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/gin-gonic/gin"
)

type MatchHandler struct {
	MatchDomainService *service.MatchDomainService
	MatchMapper        *httpMapper.MatchHTTPMapper
	PlayerMapper       *httpMapper.MatchPlayerHTTPMapper
}

func NewMatchHandler(matchDomainService *service.MatchDomainService) *MatchHandler {
	return &MatchHandler{
		MatchDomainService: matchDomainService,
		MatchMapper:        httpMapper.NewMatchHTTPMapper(),
		PlayerMapper:       httpMapper.NewMatchPlayerHTTPMapper(),
	}
}

// CreateMatch godoc
// @Summary      Create a new match
// @Description  Creates a new match with the provided data
// @Tags         matches
// @ID           createMatch
// @Accept       json
// @Produce      json
// @Param        match  body      dto.CreateMatchRequest  true  "Match data"
// @Success      201    {object}  dto.MatchResponse "Created match"
// @Failure      400    {object}  helper.AppError "Invalid input"
// @Failure      409    {object}  helper.AppError "Conflict"
// @Failure      500    {object}  helper.AppError "Internal server error"
// @Router       /admin/matches [post]
// @Security     BearerAuth
func (h *MatchHandler) CreateMatch(c *gin.Context) {
	var createRequest dto.CreateMatchRequest
	if err := c.ShouldBindJSON(&createRequest); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid match data"))
		return
	}

	// Wrap context with timeout for DB/service calls
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	// Convert DTO to domain entity
	domainMatch := h.MatchMapper.DTOToDomain(&createRequest)

	createdMatch, err := h.MatchDomainService.CreateMatch(ctx, domainMatch)
	if err != nil {
		writeDomainError(c, err, "match")
		return
	}

	matchResponse := h.MatchMapper.DomainToDTO(createdMatch)
	helper.WriteSuccessResponse(c, http.StatusCreated, matchResponse, "Match created successfully")
}

// GetMatchByID godoc
// @Summary      Get a match by ID
// @Description  Returns the details of a match by its ID
// @Tags         matches
// @ID           getMatchByID
// @Param        id   path      int  true  "Match ID"
// @Success      200  {object}  dto.MatchResponse "Match found"
// @Failure      400  {object}  helper.AppError "Invalid input"
// @Failure      404  {object}  helper.AppError "Match not found"
// @Failure      500  {object}  helper.AppError "Internal server error"
// @Router       /matches/{id} [get]
// @Security     BearerAuth
func (h *MatchHandler) GetMatchByID(c *gin.Context) {
	matchID := c.Param("id")
	id, err := strconv.ParseUint(matchID, 10, 64)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewBadRequestError("id", "Invalid match ID"))
		return
	}

	// Wrap context with timeout for DB/service calls
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	match, err := h.MatchDomainService.GetMatchByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrRecordNotFound) {
			helper.WriteErrorResponse(c, helper.NewNotFoundError("match"))
		} else {
			helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		}
		return
	}

	matchResponse := h.MatchMapper.DomainToDTO(match)
	helper.WriteSuccessResponse(c, http.StatusOK, matchResponse, "Match found successfully")
}

// GetPaginatedMatches godoc
// @Summary Get paginated matches
// @Description Retrieve matches with pagination, filters, optional sorting, and ordering.
// @Tags matches
// @Produce json
// @Param season_id query int false "Season ID"
// @Param team_id query int false "Team ID, at home or away"
// @Param status query string false "Status" Enums(scheduled, in_progress, completed, postponed, cancelled)
// @Param page query int false "Page number" default(0)
// @Param pageSize query int false "Page size" default(10)
// @Param sort query string false "Sort field"
// @Param order query string false "Sort order" Enums(asc, desc) default(desc)
// @Success 200 {object} helper.AppSuccess{data=helper.PaginatedResponse{items=[]dto.MatchResponse, totalCount=int}}
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /matches [get]
func (h *MatchHandler) GetPaginatedMatches(c *gin.Context) {
	params := readListParams(c, "kickoff", "desc")
	filter := domain.MatchFilter{Status: c.Query("status")}
	var ok bool
	if filter.SeasonID, ok = readFilterID(c, "season_id"); !ok {
		return
	}
	if filter.TeamID, ok = readFilterID(c, "team_id"); !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	matches, total, err := h.MatchDomainService.GetPaginatedMatches(ctx, filter, params.sort, params.order, params.page, params.pageSize)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		return
	}

	response := helper.PaginatedResponse{
		Items:      h.MatchMapper.DomainListToDTO(matches),
		TotalCount: total,
	}
	helper.WriteSuccessResponse(c, http.StatusOK, response, "Matches retrieved successfully")
}

// GetMatchPlayers godoc
// @Summary Get the players of a match
// @Description Retrieve the lineup of the club in a match, with what each player did in it.
// @Tags matches
// @Produce json
// @Param id path int true "Match ID"
// @Success 200 {object} helper.AppSuccess{data=[]dto.MatchPlayerResponse}
// @Failure 404 {object} helper.AppError "Match not found"
// @Router /matches/{id}/players [get]
// @Security BearerAuth
func (h *MatchHandler) GetMatchPlayers(c *gin.Context) {
	id, ok := readID(c, "match")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	players, err := h.MatchDomainService.GetMatchPlayers(ctx, id)
	if err != nil {
		writeDomainError(c, err, "match")
		return
	}
	helper.WriteSuccessResponse(c, http.StatusOK, h.PlayerMapper.DomainListToDTO(players), "Match players retrieved successfully")
}

// SaveMatchPlayers godoc
// @Summary Save the players of a match
// @Description Replace the lineup of the club in a match, what each player did in it and the MVP. The club must play the match, and the players must be in the squad of its season.
// @Tags matches
// @Accept json
// @Produce json
// @Param id path int true "Match ID"
// @Param players body dto.SaveMatchPlayersRequest true "All the players of the match"
// @Success 200 {object} helper.AppSuccess{data=[]dto.MatchPlayerResponse}
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 404 {object} helper.AppError "Match not found"
// @Failure 409 {object} helper.AppError "The club does not play, too many starters, a player outside the squad or an MVP outside the match"
// @Router /admin/matches/{id}/players [put]
// @Security BearerAuth
func (h *MatchHandler) SaveMatchPlayers(c *gin.Context) {
	id, ok := readID(c, "match")
	if !ok {
		return
	}
	var request dto.SaveMatchPlayersRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid match players"))
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	players, err := h.MatchDomainService.SaveMatchPlayers(ctx, id, h.PlayerMapper.DTOListToDomain(request.Players), request.MVPPlayerID)
	if err != nil {
		writeDomainError(c, err, "match")
		return
	}
	helper.WriteSuccessResponse(c, http.StatusOK, h.PlayerMapper.DomainListToDTO(players), "Match players saved successfully")
}

// GetNextMatchByTeamID godoc
// @Summary      Get next match for a team
// @Description  Returns the next scheduled match for a specific team
// @Tags         matches
// @ID           getNextMatchByTeamID
// @Param        id      path      int  true  "Team ID"
// @Success      200     {object}  dto.MatchResponse "Next match found"
// @Failure      400     {object}  helper.AppError "Invalid input"
// @Failure      404     {object}  helper.AppError "No upcoming matches found"
// @Failure      500     {object}  helper.AppError "Internal server error"
// @Router       /teams/{id}/next-match [get]
func (h *MatchHandler) GetNextMatchByTeamID(c *gin.Context) {
	teamIDStr := c.Param("id")
	teamID, err := strconv.ParseUint(teamIDStr, 10, 64)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewBadRequestError("id", "Invalid team ID"))
		return
	}

	// Wrap context with timeout for DB/service calls
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	match, err := h.MatchDomainService.GetNextMatchByTeamID(ctx, teamID)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		return
	}
	if match == nil {
		helper.WriteErrorResponse(c, helper.NewNotFoundError("No upcoming matches found for this team"))
		return
	}

	matchResponse := h.MatchMapper.DomainToDTO(match)
	helper.WriteSuccessResponse(c, http.StatusOK, matchResponse, "Next match found successfully")
}

// UpdateMatch godoc
// @Summary      Update an existing match
// @Description  Updates the details of an existing match by ID
// @Tags         matches
// @ID           updateMatch
// @Accept       json
// @Produce      json
// @Param        id     path      int                 true  "Match ID"
// @Param        match  body      dto.UpdateMatchRequest true  "Updated match data"
// @Success      200    {object}  dto.MatchResponse "Match updated"
// @Failure      400    {object}  helper.AppError "Invalid input"
// @Failure      404    {object}  helper.AppError "Match not found"
// @Failure      500    {object}  helper.AppError "Internal server error"
// @Router       /admin/matches/{id} [put]
// @Security     BearerAuth
func (h *MatchHandler) UpdateMatch(c *gin.Context) {
	matchID := c.Param("id")
	id, err := strconv.ParseUint(matchID, 10, 64)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewBadRequestError("id", "Invalid match ID"))
		return
	}

	var updateRequest dto.UpdateMatchRequest
	if err = c.ShouldBindJSON(&updateRequest); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid match data"))
		return
	}

	// Wrap context with timeout for DB/service calls
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	// Get the current match to apply partial updates
	existingMatch, err := h.MatchDomainService.GetMatchByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrRecordNotFound) {
			helper.WriteErrorResponse(c, helper.NewNotFoundError("match"))
		} else {
			helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		}
		return
	}

	domainMatch := h.MatchMapper.UpdateDTOToDomain(&updateRequest, existingMatch)

	updatedMatch, err := h.MatchDomainService.UpdateMatch(ctx, id, domainMatch)
	if err != nil {
		writeDomainError(c, err, "match")
		return
	}

	matchResponse := h.MatchMapper.DomainToDTO(updatedMatch)
	helper.WriteSuccessResponse(c, http.StatusOK, matchResponse, "Match updated successfully")
}

// DeleteMatch godoc
// @Summary      Delete a match
// @Description  Deletes a match by its ID
// @Tags         matches
// @ID           deleteMatch
// @Param        id   path      int  true  "Match ID"
// @Success      204 "No Content"
// @Failure      400  {object}  helper.AppError "Invalid input"
// @Failure      500  {object}  helper.AppError "Internal server error"
// @Router       /admin/matches/{id} [delete]
// @Security     BearerAuth
func (h *MatchHandler) DeleteMatch(c *gin.Context) {
	matchID := c.Param("id")
	id, err := strconv.ParseUint(matchID, 10, 64)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewBadRequestError("id", "Invalid match ID"))
		return
	}

	// Wrap context with timeout for DB/service calls
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	err = h.MatchDomainService.DeleteMatch(ctx, id)
	if err != nil && !errors.Is(err, domain.ErrRecordNotFound) {
		helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		return
	}

	c.Status(http.StatusNoContent)
}
