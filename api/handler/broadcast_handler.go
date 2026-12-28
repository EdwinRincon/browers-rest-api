package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/api/middleware"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/helper"
	"github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/EdwinRincon/browersfc-api/pkg/logger"
)

// videoTimeout leaves time for several requests to the video server.
const videoTimeout = 8 * time.Second

// BroadcastHandler opens the cameras of the team and connects their viewers.
type BroadcastHandler struct {
	service *service.BroadcastDomainService
}

func NewBroadcastHandler(service *service.BroadcastDomainService) *BroadcastHandler {
	return &BroadcastHandler{service: service}
}

// OpenCamera godoc
// @Summary Open a camera
// @Description Send the video of a phone of the team to the followers of a match, for two hours at most. It closes the previous camera of the same user.
// @Tags cameras
// @ID openCamera
// @Accept json
// @Produce json
// @Param id path int true "Match ID"
// @Param camera body dto.OpenCameraRequest true "Name and WebRTC offer"
// @Success 201 {object} helper.AppSuccess{data=dto.OpenCameraResponse}
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 401 {object} helper.AppError "No valid session"
// @Failure 404 {object} helper.AppError "Match not found"
// @Failure 409 {object} helper.AppError "The match is not on air, is not of the club or has too many cameras"
// @Failure 503 {object} helper.AppError "The cameras are not configured or do not work"
// @Router /matches/{id}/cameras [post]
// @Security BearerAuth
func (h *BroadcastHandler) OpenCamera(c *gin.Context) {
	matchID, ok := readID(c, "match")
	if !ok {
		return
	}
	var request dto.OpenCameraRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid camera"))
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), videoTimeout)
	defer cancel()

	broadcast := &domain.Broadcast{MatchID: matchID, UserID: middleware.UserID(c), Name: request.Name}
	answer, err := h.service.Open(ctx, broadcast, request.Offer, request.VideoTrack, request.AudioTrack)
	if err != nil {
		writeDomainError(c, err, "camera")
		return
	}
	logger.Info(c, "Camera opened", "event", "camera_opened", "user_id", broadcast.UserID, "broadcast_id", broadcast.ID)
	helper.WriteSuccessResponse(c, http.StatusCreated, dto.OpenCameraResponse{ID: broadcast.ID, Answer: answer}, "Camera opened successfully")
}

// CloseCamera godoc
// @Summary Close a camera
// @Description Stop the video for everybody. Administrators can close any camera, and the rest only their own.
// @Tags cameras
// @ID closeCamera
// @Param id path int true "Camera ID"
// @Success 204 "No Content"
// @Failure 401 {object} helper.AppError "No valid session"
// @Failure 403 {object} helper.AppError "The camera belongs to another person"
// @Failure 404 {object} helper.AppError "The camera is not open"
// @Failure 503 {object} helper.AppError "The video server does not work"
// @Router /cameras/{id} [delete]
// @Security BearerAuth
func (h *BroadcastHandler) CloseCamera(c *gin.Context) {
	id, ok := readID(c, "camera")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), videoTimeout)
	defer cancel()

	userID := middleware.UserID(c)
	if err := h.service.Close(ctx, id, userID, middleware.IsAdmin(c)); err != nil {
		writeDomainError(c, err, "camera")
		return
	}
	logger.Info(c, "Camera closed", "event", "camera_closed", "user_id", userID, "broadcast_id", id)
	c.Status(http.StatusNoContent)
}

// WatchCamera godoc
// @Summary Watch a camera
// @Description Take one of the places to watch a camera. The browser answers the WebRTC offer, and then keeps its place at least every 30 seconds.
// @Tags cameras
// @ID watchCamera
// @Produce json
// @Param id path int true "Camera ID"
// @Success 201 {object} helper.AppSuccess{data=dto.ViewerResponse}
// @Failure 404 {object} helper.AppError "The camera is not open"
// @Failure 409 {object} helper.AppError "There are too many viewers or the video of the month is used up"
// @Failure 503 {object} helper.AppError "The video server does not work"
// @Router /cameras/{id}/viewers [post]
func (h *BroadcastHandler) WatchCamera(c *gin.Context) {
	id, ok := readID(c, "camera")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), videoTimeout)
	defer cancel()

	viewer, offer, err := h.service.Watch(ctx, id, middleware.ClientNetwork(c.ClientIP()))
	if err != nil {
		writeDomainError(c, err, "camera")
		return
	}
	helper.WriteSuccessResponse(c, http.StatusCreated, dto.ViewerResponse{ID: viewer, Offer: offer}, "Place taken successfully")
}

// AnswerCamera godoc
// @Summary Answer the offer of a camera
// @Tags cameras
// @ID answerCamera
// @Accept json
// @Param viewer_id path string true "Viewer ID"
// @Param answer body dto.AnswerRequest true "WebRTC answer"
// @Success 204 "No Content"
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 404 {object} helper.AppError "The viewer has no place"
// @Failure 503 {object} helper.AppError "The video server does not work"
// @Router /viewers/{viewer_id}/answer [put]
func (h *BroadcastHandler) AnswerCamera(c *gin.Context) {
	var request dto.AnswerRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid answer"))
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), videoTimeout)
	defer cancel()

	if err := h.service.Answer(ctx, c.Param("viewer_id"), request.Answer); err != nil {
		writeDomainError(c, err, "viewer")
		return
	}
	c.Status(http.StatusNoContent)
}

// KeepWatching godoc
// @Summary Keep a place
// @Tags cameras
// @ID keepWatching
// @Param viewer_id path string true "Viewer ID"
// @Success 204 "No Content"
// @Failure 404 {object} helper.AppError "The viewer has no place"
// @Router /viewers/{viewer_id} [put]
func (h *BroadcastHandler) KeepWatching(c *gin.Context) {
	if err := h.service.Stay(c.Param("viewer_id")); err != nil {
		writeDomainError(c, err, "viewer")
		return
	}
	c.Status(http.StatusNoContent)
}

// StopWatching godoc
// @Summary Leave a place
// @Tags cameras
// @ID stopWatching
// @Param viewer_id path string true "Viewer ID"
// @Success 204 "No Content"
// @Router /viewers/{viewer_id} [delete]
func (h *BroadcastHandler) StopWatching(c *gin.Context) {
	h.service.Leave(c.Request.Context(), c.Param("viewer_id"))
	c.Status(http.StatusNoContent)
}
