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

	"github.com/EdwinRincon/browersfc-api/api/constants"
	"github.com/EdwinRincon/browersfc-api/helper"
	domainservice "github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const msgLastAdmin = "The last administrator with access cannot be removed"

// UserHandler handles user-related HTTP requests.
type UserHandler struct {
	UserDomainService *domainservice.UserDomainService
	RoleDomainService *domainservice.RoleDomainService
	UserMapper        *httpMapper.UserHTTPMapper
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(userDomainService *domainservice.UserDomainService, roleDomainService *domainservice.RoleDomainService) *UserHandler {
	return &UserHandler{
		UserDomainService: userDomainService,
		RoleDomainService: roleDomainService,
		UserMapper:        httpMapper.NewUserHTTPMapper(),
	}
}

// GetCurrentUser godoc
// @Summary Get current authenticated user
// @Tags users
// @ID getCurrentUser
// @Produce json
// @Success 200 {object} dto.UserResponse "Current user retrieved successfully"
// @Failure 401 {object} helper.AppError "Unauthorized"
// @Failure 404 {object} helper.AppError "User not found"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /users/me [get]
// @Security BearerAuth
func (h *UserHandler) GetCurrentUser(c *gin.Context) {
	// Get username from JWT middleware context
	username, exists := c.Get("username")
	if !exists {
		helper.WriteErrorResponse(c, helper.NewUnauthorizedError("Authentication required"))
		return
	}

	usernameStr, ok := username.(string)
	if !ok {
		helper.WriteErrorResponse(c, helper.NewInternalServerError(errors.New("invalid username format")))
		return
	}

	// Wrap context with timeout for DB/service calls
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	user, err := h.UserDomainService.GetUserByUsername(ctx, usernameStr)
	if err != nil {
		if errors.Is(err, domain.ErrRecordNotFound) {
			helper.WriteErrorResponse(c, helper.NewNotFoundError("user"))
		} else {
			helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		}
		return
	}

	// Fetch user's role information
	var roleShort *dto.RoleShort
	if user.RoleID > 0 {
		role, err := h.RoleDomainService.GetRoleByID(ctx, user.RoleID)
		if err == nil && role != nil {
			roleShort = &dto.RoleShort{
				ID:   role.ID,
				Name: role.Name,
			}
		}
	}

	// Map domain user to DTO response with role information
	userResponse := h.UserMapper.DomainToDTO(user, roleShort)
	helper.WriteSuccessResponse(c, http.StatusOK, userResponse, "Current user retrieved successfully")
}

// CreateUser godoc
// @Summary Create a new user
// @Tags users
// @ID createUser
// @Accept json
// @Produce json
// @Param user body dto.CreateUserRequest true "User data"
// @Success 201 {object} dto.UserShort "User created successfully"
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 409 {object} helper.AppError "Conflict (e.g., username exists)"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /admin/users [post]
// @Security BearerAuth
func (h *UserHandler) CreateUser(c *gin.Context) {
	var createRequest dto.CreateUserRequest
	if err := c.ShouldBindJSON(&createRequest); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", constants.MsgInvalidUserData))
		return
	}

	// Wrap context with timeout for DB/service calls
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	role, ok := h.assignableRole(ctx, c, createRequest.RoleID)
	if !ok {
		return
	}

	// Map the request to a domain User
	domainUser := h.UserMapper.DTOToDomain(&createRequest, role.ID)

	createdUser, err := h.UserDomainService.CreateUser(ctx, domainUser)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrRecordAlreadyExists):
			helper.WriteErrorResponse(c, helper.NewConflictError("username", "Username already exists"))
			return
		case errors.Is(err, domain.ErrInvalidData):
			helper.WriteErrorResponse(c, helper.NewBadRequestError("user", constants.MsgInvalidUserData))
			return
		default:
			helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
			return
		}
	}

	// Map domain user to DTO response
	response := h.UserMapper.DomainToShortDTO(createdUser)
	helper.WriteSuccessResponse(c, http.StatusCreated, response, "User created successfully")
}

// GetUserByUsername godoc
// @Summary Get a user by username
// @Tags users
// @ID getUserByUsername
// @Param username path string true "Username"
// @Success 200 {object} dto.UserResponse "User retrieved successfully"
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 403 {object} helper.AppError "Administrators only"
// @Failure 404 {object} helper.AppError "User not found"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /users/{username} [get]
// @Security BearerAuth
func (h *UserHandler) GetUserByUsername(c *gin.Context) {
	username := c.Param("username")

	// Wrap context with timeout for DB/service calls
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	user, err := h.UserDomainService.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, domain.ErrRecordNotFound) {
			helper.WriteErrorResponse(c, helper.NewNotFoundError("user"))
		} else {
			helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		}
		return
	}

	// Map domain user to DTO response
	userResponse := h.UserMapper.DomainToDTO(user, nil)
	helper.WriteSuccessResponse(c, http.StatusOK, userResponse, "User retrieved successfully")
}

// GetPaginatedUsers godoc
// @Summary Get paginated users
// @Tags users
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(0)
// @Param pageSize query int false "Page size" default(10)
// @Param sort query string false "Sort field"
// @Param order query string false "Sort order" Enums(asc, desc) default(desc)
// @Success 200 {object} helper.AppSuccess{data=helper.PaginatedResponse{items=[]dto.UserResponse, totalCount=int}}
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 403 {object} helper.AppError "Administrators only"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /users [get]
// @Security BearerAuth
func (h *UserHandler) GetPaginatedUsers(c *gin.Context) {
	sort := c.DefaultQuery("sort", "created_at")
	order := c.DefaultQuery("order", "desc")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	if page < 0 {
		page = 0
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 10
	}
	if order != "asc" && order != "desc" {
		order = "asc"
	}

	// Wrap context with timeout for DB/service calls
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	users, total, err := h.UserDomainService.GetPaginatedUsers(ctx, sort, order, page, pageSize)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		return
	}

	response := helper.PaginatedResponse{
		Items:      h.UserMapper.DomainListToDTO(users),
		TotalCount: total,
	}

	helper.WriteSuccessResponse(c, http.StatusOK, response, "Users retrieved successfully")
}

// UpdateUser godoc
// @Summary Update an existing user
// @Tags users
// @ID updateUser
// @Accept json
// @Produce json
// @Param id path string true "User ID (UUID)"
// @Param user body dto.UpdateUserRequest true "Updated user data"
// @Success 200 {object} dto.UserShort "User updated successfully"
// @Failure 400 {object} helper.AppError "Invalid input or UUID format"
// @Failure 404 {object} helper.AppError "User not found"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /admin/users/{id} [put]
// @Security BearerAuth
func (h *UserHandler) UpdateUser(c *gin.Context) {
	userIDStr := c.Param("id")
	if _, err := uuid.Parse(userIDStr); err != nil {
		helper.WriteErrorResponse(c, helper.NewBadRequestError("id", "Invalid user ID format"))
		return
	}

	var userUpdateDTO dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&userUpdateDTO); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", constants.MsgInvalidUserData))
		return
	}

	// Wrap context with timeout for DB/service calls
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	existingUser, err := h.UserDomainService.GetUserByID(ctx, userIDStr)
	if err != nil {
		if errors.Is(err, domain.ErrRecordNotFound) {
			helper.WriteErrorResponse(c, helper.NewNotFoundError("user"))
		} else {
			helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		}
		return
	}

	if userUpdateDTO.RoleID != nil {
		if _, ok := h.assignableRole(ctx, c, *userUpdateDTO.RoleID); !ok {
			return
		}
	}

	domainUpdates := h.UserMapper.UpdateDTOToDomain(&userUpdateDTO, existingUser)

	updatedUser, err := h.UserDomainService.UpdateUser(ctx, userIDStr, domainUpdates)
	if err != nil {
		if errors.Is(err, domain.ErrRecordNotFound) {
			helper.WriteErrorResponse(c, helper.NewNotFoundError("user"))
			return
		}
		if errors.Is(err, domain.ErrRecordAlreadyExists) {
			helper.WriteErrorResponse(c, helper.NewConflictError("username", "Username already exists"))
			return
		}
		if errors.Is(err, domain.ErrInvalidData) {
			helper.WriteErrorResponse(c, helper.NewBadRequestError("user", constants.MsgInvalidUserData))
			return
		}
		if errors.Is(err, domain.ErrLastAdmin) {
			helper.WriteErrorResponse(c, helper.NewRuleConflictError(helper.ReasonLastAdmin, msgLastAdmin))
			return
		}
		helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		return
	}

	// Map domain user to DTO response
	response := h.UserMapper.DomainToShortDTO(updatedUser)
	helper.WriteSuccessResponse(c, http.StatusOK, response, "User updated successfully")
}

// DeleteUser godoc
// @Summary Delete a user
// @Tags users
// @ID deleteUser
// @Param id path string true "User ID (UUID)"
// @Success 204 "No Content"
// @Failure 400 {object} helper.AppError "Invalid UUID format"
// @Router /admin/users/{id} [delete]
// @Security BearerAuth
func (h *UserHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewBadRequestError("id", "Invalid UUID format"))
		return
	}

	// Wrap context with timeout for DB/service calls
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	err = h.UserDomainService.DeleteUser(ctx, id.String())
	if errors.Is(err, domain.ErrLastAdmin) {
		helper.WriteErrorResponse(c, helper.NewRuleConflictError(helper.ReasonLastAdmin, msgLastAdmin))
		return
	}
	if err != nil && !errors.Is(err, domain.ErrRecordNotFound) {
		helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		return
	}

	c.Status(http.StatusNoContent)
}

// assignableRole returns the role that an account is going to have: the team role unless the
// request chooses another one. It writes the error response if the role cannot be used.
func (h *UserHandler) assignableRole(ctx context.Context, c *gin.Context, id uint64) (*domain.Role, bool) {
	var role *domain.Role
	var err error
	if id == 0 {
		role, err = h.RoleDomainService.GetRoleByName(ctx, constants.RoleTeam)
	} else {
		role, err = h.RoleDomainService.GetRoleByID(ctx, id)
		if errors.Is(err, domain.ErrRecordNotFound) || err == nil && !role.IsAssignable() {
			helper.WriteErrorResponse(c, helper.NewBadRequestError("role_id", "Role not found"))
			return nil, false
		}
	}
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		return nil, false
	}
	return role, true
}
