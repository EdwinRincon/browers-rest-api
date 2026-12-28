package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/helper"
	"github.com/EdwinRincon/browersfc-api/internal/domain/service"
)

// NotificationHandler lets any browser ask for notifications, without an account.
type NotificationHandler struct {
	service *service.NotificationDomainService
}

func NewNotificationHandler(service *service.NotificationDomainService) *NotificationHandler {
	return &NotificationHandler{service: service}
}

// GetKey godoc
// @Summary Get the public key of the notifications
// @Description Browsers need it to subscribe.
// @Tags notifications
// @ID getKey
// @Produce json
// @Success 200 {object} helper.AppSuccess{data=dto.NotificationKeyResponse}
// @Failure 404 {object} helper.AppError "Notifications are not configured"
// @Router /notifications/key [get]
func (h *NotificationHandler) GetKey(c *gin.Context) {
	key, err := h.service.PublicKey()
	if err != nil {
		writeNotificationError(c, err)
		return
	}
	helper.WriteSuccessResponse(c, http.StatusOK, dto.NotificationKeyResponse{PublicKey: key}, "Key retrieved successfully")
}

// Subscribe godoc
// @Summary Ask for notifications
// @Description Send a first notification to the browser and, if it is accepted, store its subscription.
// @Tags notifications
// @ID subscribe
// @Accept json
// @Param subscription body dto.SubscribeRequest true "Subscription created by the browser"
// @Success 204 "No Content"
// @Failure 400 {object} helper.AppError "Invalid subscription"
// @Failure 409 {object} helper.AppError "There is no room for more subscriptions"
// @Router /notifications/subscriptions [post]
func (h *NotificationHandler) Subscribe(c *gin.Context) {
	var request dto.SubscribeRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid subscription"))
		return
	}
	// The push service of the browser has to answer within this time
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()

	err := h.service.Subscribe(ctx, &domain.PushSubscription{
		Endpoint: request.Endpoint, P256dh: request.Keys.P256dh, Auth: request.Keys.Auth,
	})
	if err != nil {
		writeNotificationError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// Unsubscribe godoc
// @Summary Stop the notifications
// @Tags notifications
// @ID unsubscribe
// @Accept json
// @Param subscription body dto.UnsubscribeRequest true "Endpoint of the subscription"
// @Success 204 "No Content"
// @Failure 400 {object} helper.AppError "Invalid input"
// @Router /notifications/subscriptions [delete]
func (h *NotificationHandler) Unsubscribe(c *gin.Context) {
	var request dto.UnsubscribeRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid subscription"))
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.Unsubscribe(ctx, request.Endpoint); err != nil {
		writeNotificationError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func writeNotificationError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrNotificationsDisabled):
		helper.WriteErrorResponse(c, helper.NewNotFoundError("notifications"))
	case errors.Is(err, domain.ErrSubscriptionGone):
		helper.WriteErrorResponse(c, helper.NewBadRequestError("endpoint", "The subscription does not work"))
	case errors.Is(err, domain.ErrTooManySubscriptions):
		helper.WriteErrorResponse(c, helper.NewRuleConflictError(helper.ReasonTooManySubscriptions, "There is no room for more subscriptions"))
	default:
		writeDomainError(c, err, "subscription")
	}
}
