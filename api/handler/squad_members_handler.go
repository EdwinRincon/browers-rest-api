package handler

import (
	"context"
	"net/http"
	"time"

	httpMapper "github.com/EdwinRincon/browersfc-api/adapter/http"
	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/helper"
	domainservice "github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/gin-gonic/gin"
)

const squadPlace = "squad place"

// SquadMemberHandler manages the squad of the club in each season.
type SquadMemberHandler struct {
	SquadMemberDomainService *domainservice.SquadMemberDomainService
	SquadMemberMapper        *httpMapper.SquadMemberHTTPMapper
}

func NewSquadMemberHandler(squadMemberDomainService *domainservice.SquadMemberDomainService) *SquadMemberHandler {
	return &SquadMemberHandler{
		SquadMemberDomainService: squadMemberDomainService,
		SquadMemberMapper:        httpMapper.NewSquadMemberHTTPMapper(),
	}
}

// CreateSquadMember godoc
// @Summary Add a player to a squad
// @Description Add a player to the squad of the club in a season
// @Tags squad-members
// @Accept json
// @Produce json
// @Param squad_member body dto.CreateSquadMemberRequest true "Squad place"
// @Success 201 {object} helper.AppSuccess{data=dto.SquadMemberResponse}
// @Failure 400 {object} helper.AppError "Invalid input, or a player or season that does not exist"
// @Failure 409 {object} helper.AppError "The player or the number is already in the squad"
// @Router /admin/squad-members [post]
// @Security BearerAuth
func (h *SquadMemberHandler) CreateSquadMember(c *gin.Context) {
	var createRequest dto.CreateSquadMemberRequest
	if err := c.ShouldBindJSON(&createRequest); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid squad data"))
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	squadMember, err := h.SquadMemberDomainService.CreateSquadMember(ctx, h.SquadMemberMapper.DTOToDomain(&createRequest))
	if err != nil {
		writeDomainError(c, err, squadPlace)
		return
	}
	helper.WriteSuccessResponse(c, http.StatusCreated, h.SquadMemberMapper.DomainToDTO(squadMember), "Player added to the squad")
}

// GetSquadMemberByID godoc
// @Summary Get a squad place
// @Tags squad-members
// @Produce json
// @Param id path int true "Squad place ID"
// @Success 200 {object} helper.AppSuccess{data=dto.SquadMemberResponse}
// @Failure 404 {object} helper.AppError "Not found"
// @Router /squad-members/{id} [get]
// @Security BearerAuth
func (h *SquadMemberHandler) GetSquadMemberByID(c *gin.Context) {
	id, ok := readID(c, squadPlace)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	squadMember, err := h.SquadMemberDomainService.GetSquadMemberByID(ctx, id)
	if err != nil {
		writeDomainError(c, err, squadPlace)
		return
	}
	helper.WriteSuccessResponse(c, http.StatusOK, h.SquadMemberMapper.DomainToDTO(squadMember), "Squad place retrieved successfully")
}

// GetPaginatedSquadMembers godoc
// @Summary Get the squads
// @Description Retrieve squad places, with a filter by season
// @Tags squad-members
// @Produce json
// @Param season_id query int false "Season ID"
// @Param page query int false "Page number" default(0)
// @Param pageSize query int false "Page size" default(10)
// @Param sort query string false "Sort field"
// @Param order query string false "Sort order" Enums(asc, desc) default(desc)
// @Success 200 {object} helper.AppSuccess{data=helper.PaginatedResponse{items=[]dto.SquadMemberResponse, totalCount=int}}
// @Failure 400 {object} helper.AppError "Invalid input"
// @Router /squad-members [get]
// @Security BearerAuth
func (h *SquadMemberHandler) GetPaginatedSquadMembers(c *gin.Context) {
	params := readListParams(c, "created_at", "desc")
	seasonID, ok := readFilterID(c, "season_id")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	squadMembers, total, err := h.SquadMemberDomainService.GetPaginatedSquadMembers(ctx, seasonID, params.sort, params.order, params.page, params.pageSize)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		return
	}
	response := helper.PaginatedResponse{
		Items:      h.SquadMemberMapper.DomainListToDTO(squadMembers),
		TotalCount: total,
	}
	helper.WriteSuccessResponse(c, http.StatusOK, response, "Squads retrieved successfully")
}

// UpdateSquadMember godoc
// @Summary Change a squad number
// @Description Change the number of a player in a squad. Null removes it.
// @Tags squad-members
// @Accept json
// @Produce json
// @Param id path int true "Squad place ID"
// @Param squad_member body dto.UpdateSquadMemberRequest true "Squad number"
// @Success 200 {object} helper.AppSuccess{data=dto.SquadMemberResponse}
// @Failure 404 {object} helper.AppError "Not found"
// @Failure 409 {object} helper.AppError "Another player has the number"
// @Router /admin/squad-members/{id} [put]
// @Security BearerAuth
func (h *SquadMemberHandler) UpdateSquadMember(c *gin.Context) {
	id, ok := readID(c, squadPlace)
	if !ok {
		return
	}
	var updateRequest dto.UpdateSquadMemberRequest
	if err := c.ShouldBindJSON(&updateRequest); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid squad data"))
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	squadMember, err := h.SquadMemberDomainService.UpdateSquadNumber(ctx, id, updateRequest.SquadNumber)
	if err != nil {
		writeDomainError(c, err, squadPlace)
		return
	}
	helper.WriteSuccessResponse(c, http.StatusOK, h.SquadMemberMapper.DomainToDTO(squadMember), "Squad number updated successfully")
}

// DeleteSquadMember godoc
// @Summary Remove a player from a squad
// @Description Remove a player who has not been in any match that season
// @Tags squad-members
// @Param id path int true "Squad place ID"
// @Success 204 "No Content"
// @Failure 404 {object} helper.AppError "Not found"
// @Failure 409 {object} helper.AppError "The player has been in a match"
// @Router /admin/squad-members/{id} [delete]
// @Security BearerAuth
func (h *SquadMemberHandler) DeleteSquadMember(c *gin.Context) {
	id, ok := readID(c, squadPlace)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.SquadMemberDomainService.DeleteSquadMember(ctx, id); err != nil {
		writeDomainError(c, err, squadPlace)
		return
	}
	c.Status(http.StatusNoContent)
}
