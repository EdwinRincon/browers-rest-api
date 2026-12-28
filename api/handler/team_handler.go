package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	httpMapper "github.com/EdwinRincon/browersfc-api/adapter/http"
	"github.com/EdwinRincon/browersfc-api/api/constants"
	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/helper"
	domainservice "github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/gin-gonic/gin"
)

type TeamHandler struct {
	TeamDomainService *domainservice.TeamDomainService
	TeamMapper        *httpMapper.TeamHTTPMapper
}

func NewTeamHandler(teamDomainService *domainservice.TeamDomainService) *TeamHandler {
	return &TeamHandler{
		TeamDomainService: teamDomainService,
		TeamMapper:        httpMapper.NewTeamHTTPMapper(),
	}
}

// CreateTeam godoc
// @Summary Create a new team
// @Tags teams
// @ID createTeam
// @Accept json
// @Produce json
// @Param team body dto.CreateTeamRequest true "Team data"
// @Success 201 {object} dto.TeamShort "Created"
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 409 {object} helper.AppError "Conflict (e.g., team name exists)"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /admin/teams [post]
// @Security BearerAuth
func (h *TeamHandler) CreateTeam(c *gin.Context) {
	var createRequest dto.CreateTeamRequest
	if err := c.ShouldBindJSON(&createRequest); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", constants.MsgInvalidTeamData))
		return
	}

	// Wrap context with timeout for DB/service calls
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	// Map DTO to domain
	team := h.TeamMapper.DTOToDomain(&createRequest)

	createdTeam, err := h.TeamDomainService.CreateTeam(ctx, team)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidData):
			helper.WriteErrorResponse(c, helper.NewBadRequestError("body", constants.MsgInvalidTeamData))
			return
		case errors.Is(err, domain.ErrRecordAlreadyExists):
			helper.WriteErrorResponse(c, helper.NewConflictError("team", "A team with this name already exists"))
			return
		default:
			helper.WriteErrorResponse(c, domainError(err, "team"))
			return
		}
	}

	teamShort := h.TeamMapper.DomainToShortDTO(createdTeam)
	helper.WriteSuccessResponse(c, http.StatusCreated, teamShort, "Team created successfully")
}

// GetTeamByID godoc
// @Summary Get a team by ID
// @Tags teams
// @ID getTeamByID
// @Param id path int true "Team ID"
// @Success 200 {object} model.Team "Success"
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 404 {object} helper.AppError "Team not found"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /teams/{id} [get]
// @Security BearerAuth
func (h *TeamHandler) GetTeamByID(c *gin.Context) {
	teamID := c.Param("id")
	id, err := strconv.ParseUint(teamID, 10, 64)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewBadRequestError("id", constants.MsgInvalidTeamID))
		return
	}

	// Wrap context with timeout for DB/service calls
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	team, err := h.TeamDomainService.GetTeamByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrRecordNotFound) {
			helper.WriteErrorResponse(c, helper.NewNotFoundError("team"))
		} else {
			helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		}
		return
	}

	teamResponse := h.TeamMapper.DomainToDTO(team)
	helper.WriteSuccessResponse(c, http.StatusOK, teamResponse, "Team found successfully")
}

// GetClub godoc
// @Summary Get the club
// @Description Retrieve the team of the club that owns the website.
// @Tags club
// @Produce json
// @Success 200 {object} helper.AppSuccess{data=dto.TeamResponse}
// @Failure 404 {object} helper.AppError "No team is the club yet"
// @Router /club [get]
func (h *TeamHandler) GetClub(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	club, err := h.TeamDomainService.GetClub(ctx)
	if err != nil {
		writeDomainError(c, err, "club")
		return
	}
	helper.WriteSuccessResponse(c, http.StatusOK, h.TeamMapper.DomainToDTO(club), "Club retrieved successfully")
}

// GetPaginatedTeams godoc
// @Summary Get paginated teams
// @Tags teams
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(0)
// @Param pageSize query int false "Page size" default(10)
// @Param sort query string false "Sort field"
// @Param order query string false "Sort order" Enums(asc, desc) default(asc)
// @Success 200 {object} helper.AppSuccess{data=helper.PaginatedResponse{items=[]dto.TeamResponse, totalCount=int}}
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /teams [get]
// @Security BearerAuth
func (h *TeamHandler) GetPaginatedTeams(c *gin.Context) {
	sort := c.DefaultQuery("sort", "id")
	order := c.DefaultQuery("order", "asc")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	if page < 0 {
		page = 0
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// Wrap context with timeout for DB/service calls
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	teams, total, err := h.TeamDomainService.GetPaginatedTeams(ctx, sort, order, page, pageSize)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		return
	}

	response := helper.PaginatedResponse{
		Items:      h.TeamMapper.DomainListToDTO(teams),
		TotalCount: total,
	}

	helper.WriteSuccessResponse(c, http.StatusOK, response, "Teams retrieved successfully")
}

// UpdateTeam godoc
// @Summary Update a team
// @Tags teams
// @ID updateTeam
// @Accept json
// @Produce json
// @Param id path int true "Team ID"
// @Param team body dto.UpdateTeamRequest true "Updated team data"
// @Success 200 {object} dto.TeamResponse "Success"
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 404 {object} helper.AppError "Team not found"
// @Failure 409 {object} helper.AppError "Conflict (e.g., team name exists)"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /admin/teams/{id} [put]
// @Security BearerAuth
func (h *TeamHandler) UpdateTeam(c *gin.Context) {
	teamID := c.Param("id")
	id, err := strconv.ParseUint(teamID, 10, 64)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewBadRequestError("id", constants.MsgInvalidTeamID))
		return
	}

	var updateTeamRequest dto.UpdateTeamRequest
	if err = c.ShouldBindJSON(&updateTeamRequest); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", constants.MsgInvalidTeamData))
		return
	}

	// Wrap context with timeout for DB/service calls
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	existingTeam, err := h.TeamDomainService.GetTeamByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrRecordNotFound) {
			helper.WriteErrorResponse(c, helper.NewNotFoundError("team"))
		} else {
			helper.WriteErrorResponse(c, domainError(err, "team"))
		}
		return
	}

	updates := h.TeamMapper.UpdateDTOToDomain(&updateTeamRequest, existingTeam)

	updatedTeam, err := h.TeamDomainService.UpdateTeam(ctx, id, updates)
	if err != nil {
		if errors.Is(err, domain.ErrRecordNotFound) {
			helper.WriteErrorResponse(c, helper.NewNotFoundError("team"))
		} else if errors.Is(err, domain.ErrInvalidData) {
			helper.WriteErrorResponse(c, helper.NewBadRequestError("body", constants.MsgInvalidTeamData))
		} else if errors.Is(err, domain.ErrRecordAlreadyExists) {
			helper.WriteErrorResponse(c, helper.NewConflictError("team", "A team with this name already exists"))
		} else {
			helper.WriteErrorResponse(c, domainError(err, "team"))
		}
		return
	}

	teamResponse := h.TeamMapper.DomainToDTO(updatedTeam)
	helper.WriteSuccessResponse(c, http.StatusOK, teamResponse, "Team updated successfully")
}

// DeleteTeam godoc
// @Summary Delete a team
// @Tags teams
// @ID deleteTeam
// @Param id path int true "Team ID"
// @Success 204 "No Content"
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 404 {object} helper.AppError "Team not found"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /admin/teams/{id} [delete]
// @Security BearerAuth
func (h *TeamHandler) DeleteTeam(c *gin.Context) {
	teamID := c.Param("id")
	id, err := strconv.ParseUint(teamID, 10, 64)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewBadRequestError("id", constants.MsgInvalidTeamID))
		return
	}

	// Wrap context with timeout for DB/service calls
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	err = h.TeamDomainService.DeleteTeam(ctx, id)
	if err != nil {
		writeDomainError(c, err, "team")
		return
	}

	c.Status(http.StatusNoContent)
}
