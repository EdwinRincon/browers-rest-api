package handler

import (
	"context"
	"net/http"
	"time"

	httpMapper "github.com/EdwinRincon/browersfc-api/adapter/http"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/helper"
	domainservice "github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/gin-gonic/gin"
)

type RoleHandler struct {
	RoleDomainService *domainservice.RoleDomainService
	RoleMapper        *httpMapper.RoleHTTPMapper
}

func NewRoleHandler(roleDomainService *domainservice.RoleDomainService) *RoleHandler {
	return &RoleHandler{
		RoleDomainService: roleDomainService,
		RoleMapper:        httpMapper.NewRoleHTTPMapper(),
	}
}

// GetPaginatedRoles godoc
// @Summary Get paginated roles
// @Tags roles
// @ID getPaginatedRoles
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(0)
// @Param pageSize query int false "Page size" default(10)
// @Param sort query string false "Sort field"
// @Param order query string false "Sort order" Enums(asc, desc) default(desc)
// @Success 200 {object} helper.AppSuccess{data=helper.PaginatedResponse{items=[]dto.RoleResponse, totalCount=int}}
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 401 {object} helper.AppError "No valid session"
// @Failure 403 {object} helper.AppError "Only for administrators"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /admin/roles [get]
// @Security BearerAuth
func (h *RoleHandler) GetPaginatedRoles(c *gin.Context) {
	params := readListParams(c, "created_at", "desc", 100)

	// Wrap context with timeout for DB/service calls
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	// Convert page to 1-based indexing for domain service
	domainRoles, total, err := h.RoleDomainService.GetPaginatedRoles(ctx, params.sort, params.order, params.page, params.pageSize)
	if err != nil {
		writeListError(c, err)
		return
	}

	// Convert domain roles directly to response DTOs
	// Convert pointer slice to value slice for the new mapper
	roleValues := make([]domain.Role, len(domainRoles))
	for i, rolePtr := range domainRoles {
		roleValues[i] = *rolePtr
	}

	response := helper.PaginatedResponse{
		Items:      h.RoleMapper.DomainListToDTO(roleValues),
		TotalCount: total,
	}

	helper.WriteSuccessResponse(c, http.StatusOK, response, "Roles retrieved successfully")
}
