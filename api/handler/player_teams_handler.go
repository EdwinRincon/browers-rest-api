package handler

import (
	"context"
	"net/http"
	"time"

	httpMapper "github.com/EdwinRincon/browersfc-api/adapter/http"
	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/helper"
	domainservice "github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/gin-gonic/gin"
)

const squadPlace = "squad place"

// PlayerTeamHandler manages the squads: the players that each team has in each season.
type PlayerTeamHandler struct {
	PlayerTeamDomainService *domainservice.PlayerTeamDomainService
	PlayerTeamMapper        *httpMapper.PlayerTeamHTTPMapper
}

func NewPlayerTeamHandler(playerTeamDomainService *domainservice.PlayerTeamDomainService) *PlayerTeamHandler {
	return &PlayerTeamHandler{
		PlayerTeamDomainService: playerTeamDomainService,
		PlayerTeamMapper:        httpMapper.NewPlayerTeamHTTPMapper(),
	}
}

// CreatePlayerTeam godoc
// @Summary Add a player to a squad
// @Description Add a player to the squad of a team in a season
// @Tags player-teams
// @Accept json
// @Produce json
// @Param player_team body dto.CreatePlayerTeamRequest true "Squad place"
// @Success 201 {object} helper.AppSuccess{data=dto.PlayerTeamResponse}
// @Failure 400 {object} helper.AppError "Invalid input, or a player, team or season that does not exist"
// @Failure 409 {object} helper.AppError "The player or the number is already in the squad"
// @Router /admin/player-teams [post]
// @Security BearerAuth
func (h *PlayerTeamHandler) CreatePlayerTeam(c *gin.Context) {
	var createRequest dto.CreatePlayerTeamRequest
	if err := c.ShouldBindJSON(&createRequest); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid squad data"))
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	playerTeam, err := h.PlayerTeamDomainService.CreatePlayerTeam(ctx, h.PlayerTeamMapper.DTOToDomain(&createRequest))
	if err != nil {
		writeDomainError(c, err, squadPlace)
		return
	}
	helper.WriteSuccessResponse(c, http.StatusCreated, h.PlayerTeamMapper.DomainToDTO(playerTeam), "Player added to the squad")
}

// GetPlayerTeamByID godoc
// @Summary Get a squad place
// @Tags player-teams
// @Produce json
// @Param id path int true "Squad place ID"
// @Success 200 {object} helper.AppSuccess{data=dto.PlayerTeamResponse}
// @Failure 404 {object} helper.AppError "Not found"
// @Router /player-teams/{id} [get]
// @Security BearerAuth
func (h *PlayerTeamHandler) GetPlayerTeamByID(c *gin.Context) {
	id, ok := readID(c, squadPlace)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	playerTeam, err := h.PlayerTeamDomainService.GetPlayerTeamByID(ctx, id)
	if err != nil {
		writeDomainError(c, err, squadPlace)
		return
	}
	helper.WriteSuccessResponse(c, http.StatusOK, h.PlayerTeamMapper.DomainToDTO(playerTeam), "Squad place retrieved successfully")
}

// GetPaginatedPlayerTeams godoc
// @Summary Get the squads
// @Description Retrieve squad places, with filters by season and team
// @Tags player-teams
// @Produce json
// @Param season_id query int false "Season ID"
// @Param team_id query int false "Team ID"
// @Param page query int false "Page number" default(0)
// @Param pageSize query int false "Page size" default(10)
// @Param sort query string false "Sort field"
// @Param order query string false "Sort order" Enums(asc, desc) default(desc)
// @Success 200 {object} helper.AppSuccess{data=helper.PaginatedResponse{items=[]dto.PlayerTeamResponse, totalCount=int}}
// @Failure 400 {object} helper.AppError "Invalid input"
// @Router /player-teams [get]
// @Security BearerAuth
func (h *PlayerTeamHandler) GetPaginatedPlayerTeams(c *gin.Context) {
	params := readListParams(c, "created_at", "desc")
	var filter domain.PlayerTeamFilter
	var ok bool
	if filter.SeasonID, ok = readFilterID(c, "season_id"); !ok {
		return
	}
	if filter.TeamID, ok = readFilterID(c, "team_id"); !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	playerTeams, total, err := h.PlayerTeamDomainService.GetPaginatedPlayerTeams(ctx, filter, params.sort, params.order, params.page, params.pageSize)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		return
	}
	response := helper.PaginatedResponse{
		Items:      h.PlayerTeamMapper.DomainListToDTO(playerTeams),
		TotalCount: total,
	}
	helper.WriteSuccessResponse(c, http.StatusOK, response, "Squads retrieved successfully")
}

// UpdatePlayerTeam godoc
// @Summary Change a squad number
// @Description Change the number of a player in a squad. Null removes it.
// @Tags player-teams
// @Accept json
// @Produce json
// @Param id path int true "Squad place ID"
// @Param player_team body dto.UpdatePlayerTeamRequest true "Squad number"
// @Success 200 {object} helper.AppSuccess{data=dto.PlayerTeamResponse}
// @Failure 404 {object} helper.AppError "Not found"
// @Failure 409 {object} helper.AppError "Another player has the number"
// @Router /admin/player-teams/{id} [put]
// @Security BearerAuth
func (h *PlayerTeamHandler) UpdatePlayerTeam(c *gin.Context) {
	id, ok := readID(c, squadPlace)
	if !ok {
		return
	}
	var updateRequest dto.UpdatePlayerTeamRequest
	if err := c.ShouldBindJSON(&updateRequest); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid squad data"))
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	playerTeam, err := h.PlayerTeamDomainService.UpdateSquadNumber(ctx, id, updateRequest.SquadNumber)
	if err != nil {
		writeDomainError(c, err, squadPlace)
		return
	}
	helper.WriteSuccessResponse(c, http.StatusOK, h.PlayerTeamMapper.DomainToDTO(playerTeam), "Squad number updated successfully")
}

// DeletePlayerTeam godoc
// @Summary Remove a player from a squad
// @Description Remove a player who has not been in any match of the team that season
// @Tags player-teams
// @Param id path int true "Squad place ID"
// @Success 204 "No Content"
// @Failure 404 {object} helper.AppError "Not found"
// @Failure 409 {object} helper.AppError "The player has been in a match"
// @Router /admin/player-teams/{id} [delete]
// @Security BearerAuth
func (h *PlayerTeamHandler) DeletePlayerTeam(c *gin.Context) {
	id, ok := readID(c, squadPlace)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.PlayerTeamDomainService.DeletePlayerTeam(ctx, id); err != nil {
		writeDomainError(c, err, squadPlace)
		return
	}
	c.Status(http.StatusNoContent)
}
