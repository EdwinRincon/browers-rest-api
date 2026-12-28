package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	httpMapper "github.com/EdwinRincon/browersfc-api/adapter/http"
	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/helper"
	"github.com/EdwinRincon/browersfc-api/internal/domain/service"
)

const (
	// streamDuration ends each connection, and the browser opens another one. The new requests
	// tell the host that the API is in use, so that it does not stop it during a match.
	streamDuration = 10 * time.Minute
	// pingInterval is below the time that proxies wait before closing a silent connection.
	pingInterval       = 25 * time.Second
	streamWriteTimeout = 10 * time.Second
)

// LiveMatchHandler serves a match while it is played.
type LiveMatchHandler struct {
	service *service.LiveMatchDomainService
	mapper  *httpMapper.LiveMatchHTTPMapper
}

func NewLiveMatchHandler(service *service.LiveMatchDomainService) *LiveMatchHandler {
	return &LiveMatchHandler{service: service, mapper: httpMapper.NewLiveMatchHTTPMapper()}
}

// GetGoals godoc
// @Summary Get the goals of a match
// @Description Retrieve the goals noted during a match of the club, in the order they were scored.
// @Tags live
// @ID getGoals
// @Produce json
// @Param id path int true "Match ID"
// @Success 200 {object} helper.AppSuccess{data=[]dto.GoalResponse}
// @Failure 404 {object} helper.AppError "Match not found"
// @Router /matches/{id}/goals [get]
func (h *LiveMatchHandler) GetGoals(c *gin.Context) {
	id, ok := readID(c, "match")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	live, err := h.service.Current(ctx, id)
	if err != nil {
		writeDomainError(c, err, "match")
		return
	}
	helper.WriteSuccessResponse(c, http.StatusOK, h.mapper.GoalsToDTO(live.Goals), "Goals retrieved successfully")
}

// Stream godoc
// @Summary Follow a match
// @Description Server-sent events with the state of the match: one at the beginning and one with each change.
// @Tags live
// @ID stream
// @Produce text/event-stream
// @Param id path int true "Match ID"
// @Success 200 {object} dto.LiveMatchResponse
// @Failure 404 {object} helper.AppError "Match not found"
// @Failure 429 {object} helper.AppError "Too many connections"
// @Router /matches/{id}/live [get]
func (h *LiveMatchHandler) Stream(c *gin.Context) {
	id, ok := readID(c, "match")
	if !ok {
		return
	}
	// Following before reading the current state leaves no gap between them
	changes, stop := h.service.Follow(id)
	defer stop()

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	current, err := h.service.Current(ctx, id)
	cancel()
	if err != nil {
		writeDomainError(c, err, "match")
		return
	}

	stream := newEventStream(c)
	if !stream.send(h.mapper.DomainToDTO(current)) {
		return
	}
	follow(c, stream, changes, func(live domain.LiveMatch) any { return h.mapper.DomainToDTO(&live) })
}

// follow sends each change until the client leaves, the changes end or the connection is old.
func follow[T any](c *gin.Context, stream *eventStream, changes <-chan T, toDTO func(T) any) {
	end := time.After(streamDuration)
	ping := time.NewTicker(pingInterval)
	defer ping.Stop()
	for {
		sent := true
		select {
		case change, open := <-changes:
			sent = open && stream.send(toDTO(change))
		case <-ping.C:
			sent = stream.write(": ping\n\n")
		case <-end:
			return
		case <-c.Request.Context().Done():
			return
		}
		if !sent {
			return
		}
	}
}

// eventStream writes server-sent events. The timeouts of the server are for short requests, so
// each write has its own.
type eventStream struct {
	writer     gin.ResponseWriter
	controller *http.ResponseController
}

func newEventStream(c *gin.Context) *eventStream {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache, no-transform")
	c.Header("X-Accel-Buffering", "no") // Makes nginx send each event at once

	stream := &eventStream{writer: c.Writer, controller: http.NewResponseController(c.Writer)}
	// The connection only sends from here on. The error means that it has no deadline to remove
	_ = stream.controller.SetReadDeadline(time.Time{})
	return stream
}

func (s *eventStream) send(data any) bool {
	encoded, err := json.Marshal(data)
	return err == nil && s.write(fmt.Sprintf("data: %s\n\n", encoded))
}

// write reports whether the client is still there.
func (s *eventStream) write(text string) bool {
	_ = s.controller.SetWriteDeadline(time.Now().Add(streamWriteTimeout))
	if _, err := s.writer.WriteString(text); err != nil {
		return false
	}
	return s.controller.Flush() == nil
}

// StartMatch godoc
// @Summary Start a match
// @Description Put a match of the club in play, at 0-0, and notify the followers.
// @Tags live
// @ID startMatch
// @Param id path int true "Match ID"
// @Success 204 "No Content"
// @Failure 401 {object} helper.AppError "No valid session"
// @Failure 403 {object} helper.AppError "Only for administrators"
// @Failure 404 {object} helper.AppError "Match not found"
// @Failure 409 {object} helper.AppError "The match was already played or the club does not play it"
// @Router /admin/matches/{id}/start [post]
// @Security BearerAuth
func (h *LiveMatchHandler) StartMatch(c *gin.Context) {
	h.change(c, h.service.Start)
}

// FinishMatch godoc
// @Summary Finish a match
// @Description End a match in play and notify the followers.
// @Tags live
// @ID finishMatch
// @Param id path int true "Match ID"
// @Success 204 "No Content"
// @Failure 401 {object} helper.AppError "No valid session"
// @Failure 403 {object} helper.AppError "Only for administrators"
// @Failure 404 {object} helper.AppError "Match not found"
// @Failure 409 {object} helper.AppError "The match is not in play"
// @Router /admin/matches/{id}/finish [post]
// @Security BearerAuth
func (h *LiveMatchHandler) FinishMatch(c *gin.Context) {
	h.change(c, h.service.Finish)
}

// AddGoal godoc
// @Summary Add a goal
// @Description Add a goal to a match in play, to its score and to the data of the scorer, and notify the followers.
// @Tags live
// @ID addGoal
// @Accept json
// @Param id path int true "Match ID"
// @Param goal body dto.AddGoalRequest true "Team and scorer"
// @Success 204 "No Content"
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 401 {object} helper.AppError "No valid session"
// @Failure 403 {object} helper.AppError "Only for administrators"
// @Failure 404 {object} helper.AppError "Match not found"
// @Failure 409 {object} helper.AppError "The match is not in play, the player is not in the lineup or there are newer goals"
// @Router /admin/matches/{id}/goals [post]
// @Security BearerAuth
func (h *LiveMatchHandler) AddGoal(c *gin.Context) {
	var request dto.AddGoalRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid goal"))
		return
	}
	h.change(c, func(ctx context.Context, id uint64) error {
		return h.service.AddGoal(ctx, id, request.TeamID, request.PlayerID, request.LastGoalID)
	})
}

// UndoGoal godoc
// @Summary Undo the last goal
// @Description Remove the last goal of a match in play and send the correct score to the followers.
// @Tags live
// @ID undoGoal
// @Param id path int true "Match ID"
// @Param goal_id path int true "ID of the last goal"
// @Success 204 "No Content"
// @Failure 401 {object} helper.AppError "No valid session"
// @Failure 403 {object} helper.AppError "Only for administrators"
// @Failure 404 {object} helper.AppError "Match not found"
// @Failure 409 {object} helper.AppError "The match is not in play or it is not the last goal"
// @Router /admin/matches/{id}/goals/{goal_id} [delete]
// @Security BearerAuth
func (h *LiveMatchHandler) UndoGoal(c *gin.Context) {
	goalID, ok := readPathID(c, "goal_id", "goal")
	if !ok {
		return
	}
	h.change(c, func(ctx context.Context, id uint64) error {
		return h.service.UndoGoal(ctx, id, goalID)
	})
}

func (h *LiveMatchHandler) change(c *gin.Context, change func(ctx context.Context, matchID uint64) error) {
	id, ok := readID(c, "match")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := change(ctx, id); err != nil {
		writeDomainError(c, err, "match")
		return
	}
	c.Status(http.StatusNoContent)
}
