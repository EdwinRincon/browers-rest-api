package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/config"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/helper"
	domainservice "github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/EdwinRincon/browersfc-api/pkg/logger"
	"github.com/EdwinRincon/browersfc-api/pkg/security"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	authTokenCookie = "token"
	sessionMaxAge   = int(domain.SessionDuration / time.Second)
	authTimeout     = 5 * time.Second
)

// AuthHandler handles logins, invitations and the passkeys of the current user.
type AuthHandler struct {
	authentication *domainservice.AuthenticationDomainService
	passkeys       *domainservice.PasskeyDomainService
	web            config.Web
}

// NewAuthHandler creates a new AuthHandler. Invitation links point to the given website.
func NewAuthHandler(authentication *domainservice.AuthenticationDomainService, passkeys *domainservice.PasskeyDomainService, web config.Web) *AuthHandler {
	return &AuthHandler{authentication: authentication, passkeys: passkeys, web: web}
}

// BeginLogin godoc
// @Summary Start a login with a passkey
// @Tags auth
// @ID beginLogin
// @Produce json
// @Success 200 {object} helper.AppSuccess{data=dto.CeremonyResponse}
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /auth/login/begin [post]
func (h *AuthHandler) BeginLogin(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), authTimeout)
	defer cancel()

	ceremony, err := h.passkeys.BeginLogin(ctx)
	h.writeCeremony(c, ceremony, err)
}

// BeginReauthentication godoc
// @Summary Start a repeated login of the current user
// @Description Sensitive operations need a recent login. Finish it with /auth/login/finish.
// @Tags auth
// @ID beginReauthentication
// @Produce json
// @Success 200 {object} helper.AppSuccess{data=dto.CeremonyResponse}
// @Failure 401 {object} helper.AppError "Unauthorized"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /auth/reauthentication/begin [post]
// @Security BearerAuth
func (h *AuthHandler) BeginReauthentication(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), authTimeout)
	defer cancel()

	ceremony, err := h.passkeys.BeginReauthentication(ctx, c.GetString("user_id"))
	h.writeCeremony(c, ceremony, err)
}

// FinishLogin godoc
// @Summary Finish a login with a passkey
// @Description Sets the session cookie
// @Tags auth
// @ID finishLogin
// @Accept json
// @Param credential body dto.FinishLoginRequest true "Response of the browser"
// @Success 204 "Logged in"
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 401 {object} helper.AppError "The passkey was not accepted"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /auth/login/finish [post]
func (h *AuthHandler) FinishLogin(c *gin.Context) {
	var request dto.FinishLoginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid login data"))
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), authTimeout)
	defer cancel()

	user, err := h.passkeys.FinishLogin(ctx, request.ChallengeID, request.Credential)
	if errors.Is(err, domain.ErrInvalidPasskey) {
		logRejection(c, err, "login_failed")
		helper.WriteErrorResponse(c, helper.NewUnauthorizedError("The passkey was not accepted"))
		return
	}
	if err != nil {
		h.writeError(c, err, "login_failed")
		return
	}
	h.logIn(ctx, c, user, "login_succeeded")
}

// BeginInvitation godoc
// @Summary Open an invitation
// @Tags auth
// @ID beginInvitation
// @Accept json
// @Produce json
// @Param invitation body dto.BeginInvitationRequest true "Secret of the link"
// @Success 200 {object} helper.AppSuccess{data=dto.CeremonyResponse}
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 404 {object} helper.AppError "The invitation expired or was already used"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /auth/invitations/begin [post]
func (h *AuthHandler) BeginInvitation(c *gin.Context) {
	var request dto.BeginInvitationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid invitation data"))
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), authTimeout)
	defer cancel()

	ceremony, err := h.passkeys.BeginInvitation(ctx, request.Token)
	h.writeCeremony(c, ceremony, err)
}

// FinishInvitation godoc
// @Summary Create the passkey of an invited user
// @Description Replaces their previous passkeys and sets the session cookie
// @Tags auth
// @ID finishInvitation
// @Accept json
// @Param passkey body dto.FinishInvitationRequest true "Response of the browser"
// @Success 204 "Passkey created and logged in"
// @Failure 400 {object} helper.AppError "Invalid input, or the passkey was not accepted"
// @Failure 404 {object} helper.AppError "The invitation expired or was already used"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /auth/invitations/finish [post]
func (h *AuthHandler) FinishInvitation(c *gin.Context) {
	var request dto.FinishInvitationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid invitation data"))
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), authTimeout)
	defer cancel()

	user, err := h.passkeys.FinishInvitation(ctx, request.Token, request.ChallengeID, request.Name, request.Credential)
	if err != nil {
		h.writeError(c, err, "invitation_failed")
		return
	}
	h.logIn(ctx, c, user, "invitation_redeemed")
}

// CreateInvitation godoc
// @Summary Create an invitation link for a user
// @Description The link gives access to the account. It works once, for 24 hours, and cancels the previous one.
// @Tags auth
// @ID createInvitation
// @Produce json
// @Param id path string true "User ID"
// @Success 201 {object} helper.AppSuccess{data=dto.InvitationResponse}
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 403 {object} helper.AppError "Not an administrator, or a recent login is required"
// @Failure 401 {object} helper.AppError "No valid session"
// @Failure 404 {object} helper.AppError "User not found"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /admin/users/{id}/invitation [post]
// @Security BearerAuth
func (h *AuthHandler) CreateInvitation(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewBadRequestError("id", "Invalid user ID format"))
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), authTimeout)
	defer cancel()

	token, expiresAt, err := h.passkeys.CreateInvitation(ctx, userID.String())
	if errors.Is(err, domain.ErrInvalidData) {
		helper.WriteErrorResponse(c, helper.NewBadRequestError("role_id", "The role of the user has no access"))
		return
	}
	if err != nil {
		h.writeError(c, err, "invitation_failed")
		return
	}
	logger.Info(c, "Invitation created", "event", "invitation_created",
		"user_id", c.GetString("user_id"), "invited_user_id", userID.String(), "ip", c.ClientIP())

	c.Header("Cache-Control", "no-store")
	helper.WriteSuccessResponse(c, http.StatusCreated, dto.InvitationResponse{
		URL:       h.web.InvitationURL(token),
		ExpiresAt: expiresAt,
	}, "Invitation created")
}

// GetPasskeys godoc
// @Summary List the passkeys of the current user
// @Tags auth
// @ID getPasskeys
// @Produce json
// @Success 200 {object} helper.AppSuccess{data=[]dto.PasskeyResponse}
// @Failure 401 {object} helper.AppError "Unauthorized"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /users/me/passkeys [get]
// @Security BearerAuth
func (h *AuthHandler) GetPasskeys(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), authTimeout)
	defer cancel()

	passkeys, err := h.passkeys.ListPasskeys(ctx, c.GetString("user_id"))
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		return
	}
	response := make([]dto.PasskeyResponse, len(passkeys))
	for i := range passkeys {
		response[i] = toPasskeyResponse(&passkeys[i])
	}
	helper.WriteSuccessResponse(c, http.StatusOK, response, "Passkeys retrieved successfully")
}

// BeginAddPasskey godoc
// @Summary Start adding a passkey to the current user
// @Tags auth
// @ID beginAddPasskey
// @Produce json
// @Success 200 {object} helper.AppSuccess{data=dto.CeremonyResponse}
// @Failure 400 {object} helper.AppError "Too many passkeys"
// @Failure 401 {object} helper.AppError "Unauthorized"
// @Failure 403 {object} helper.AppError "A recent login is required"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /users/me/passkeys/begin [post]
// @Security BearerAuth
func (h *AuthHandler) BeginAddPasskey(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), authTimeout)
	defer cancel()

	ceremony, err := h.passkeys.BeginAddPasskey(ctx, c.GetString("user_id"))
	h.writeCeremony(c, ceremony, err)
}

// FinishAddPasskey godoc
// @Summary Add a passkey to the current user
// @Tags auth
// @ID finishAddPasskey
// @Accept json
// @Produce json
// @Param passkey body dto.RegisterPasskeyRequest true "Response of the browser"
// @Success 201 {object} helper.AppSuccess{data=dto.PasskeyResponse}
// @Failure 400 {object} helper.AppError "Invalid input, or the passkey was not accepted"
// @Failure 401 {object} helper.AppError "Unauthorized"
// @Failure 403 {object} helper.AppError "A recent login is required"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /users/me/passkeys/finish [post]
// @Security BearerAuth
func (h *AuthHandler) FinishAddPasskey(c *gin.Context) {
	var request dto.RegisterPasskeyRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid passkey data"))
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), authTimeout)
	defer cancel()

	userID := c.GetString("user_id")
	passkey, err := h.passkeys.FinishAddPasskey(ctx, userID, request.ChallengeID, request.Name, request.Credential)
	if err != nil {
		h.writeError(c, err, "passkey_rejected")
		return
	}
	logger.Info(c, "Passkey added", "event", "passkey_added", "user_id", userID, "ip", c.ClientIP())
	helper.WriteSuccessResponse(c, http.StatusCreated, toPasskeyResponse(passkey), "Passkey added")
}

// DeletePasskey godoc
// @Summary Delete a passkey of the current user
// @Tags auth
// @ID deletePasskey
// @Param id path string true "Passkey ID"
// @Success 204 "Deleted"
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 401 {object} helper.AppError "Unauthorized"
// @Failure 403 {object} helper.AppError "A recent login is required"
// @Failure 404 {object} helper.AppError "Passkey not found"
// @Failure 409 {object} helper.AppError "It is the only passkey"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /users/me/passkeys/{id} [delete]
// @Security BearerAuth
func (h *AuthHandler) DeletePasskey(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewBadRequestError("id", "Invalid passkey ID format"))
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), authTimeout)
	defer cancel()

	userID := c.GetString("user_id")
	if err := h.passkeys.DeletePasskey(ctx, userID, id.String()); err != nil {
		h.writeError(c, err, "passkey_deletion_failed")
		return
	}
	logger.Info(c, "Passkey deleted", "event", "passkey_deleted", "user_id", userID, "ip", c.ClientIP())
	c.Status(http.StatusNoContent)
}

// Logout godoc
// @Summary Log out
// @Description Ends every session of the user and clears the session cookie
// @Tags auth
// @ID logout
// @Success 204 "Logged out"
// @Failure 401 {object} helper.AppError "Unauthorized"
// @Failure 500 {object} helper.AppError "Internal server error"
// @Router /auth/logout [post]
// @Security BearerAuth
func (h *AuthHandler) Logout(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), authTimeout)
	defer cancel()

	userID := c.GetString("user_id")
	if err := h.authentication.RevokeSessions(ctx, userID); err != nil {
		helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		return
	}
	security.SetSecureCookie(c, authTokenCookie, "", -1)
	logger.Info(c, "User logged out", "event", "logout", "user_id", userID)
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) logIn(ctx context.Context, c *gin.Context, user *domain.User, event string) {
	token, err := h.authentication.GenerateToken(ctx, user)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		return
	}
	security.SetSecureCookie(c, authTokenCookie, token, sessionMaxAge)
	c.Header("Cache-Control", "no-store")
	logger.Info(c, "User logged in", "event", event, "user_id", user.ID, "ip", c.ClientIP())
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) writeCeremony(c *gin.Context, ceremony *domainservice.Ceremony, err error) {
	if err != nil {
		h.writeError(c, err, "passkey_rejected")
		return
	}
	helper.WriteSuccessResponse(c, http.StatusOK, toCeremonyResponse(ceremony), "Passkey operation started")
}

// writeError tells the client what to do next. The reason of a rejection only goes to the logs.
func (h *AuthHandler) writeError(c *gin.Context, err error, event string) {
	switch {
	case errors.Is(err, domain.ErrInvalidPasskey):
		logRejection(c, err, event)
		helper.WriteErrorResponse(c, helper.NewBadRequestError("credential", "The passkey was not accepted"))
	case errors.Is(err, domain.ErrInvalidInvitation):
		logRejection(c, err, event)
		helper.WriteErrorResponse(c, helper.NewNotFoundError("invitation"))
	case errors.Is(err, domain.ErrInvalidData):
		helper.WriteErrorResponse(c, helper.NewBadRequestError("passkey", "Invalid passkey data"))
	case errors.Is(err, domain.ErrRecordNotFound):
		helper.WriteErrorResponse(c, helper.NewNotFoundError("record"))
	case errors.Is(err, domain.ErrLastPasskey):
		helper.WriteErrorResponse(c, helper.NewRuleConflictError(helper.ReasonLastPasskey, "The only passkey cannot be deleted"))
	case errors.Is(err, domain.ErrRecordAlreadyExists):
		helper.WriteErrorResponse(c, helper.NewConflictError("passkey", "The passkey is already registered"))
	default:
		helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
	}
}

func logRejection(c *gin.Context, err error, event string) {
	logger.Warn(c, "Authentication rejected", "event", event, "reason", err.Error(), "ip", c.ClientIP())
}

func toCeremonyResponse(ceremony *domainservice.Ceremony) dto.CeremonyResponse {
	return dto.CeremonyResponse{ChallengeID: ceremony.ChallengeID, Options: ceremony.Options}
}

func toPasskeyResponse(passkey *domain.Passkey) dto.PasskeyResponse {
	return dto.PasskeyResponse{ID: passkey.ID, Name: passkey.Name, CreatedAt: passkey.CreatedAt, LastUsedAt: passkey.LastUsedAt}
}
