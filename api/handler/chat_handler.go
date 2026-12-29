package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	httpMapper "github.com/EdwinRincon/browersfc-api/adapter/http"
	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/api/middleware"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/helper"
	"github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/EdwinRincon/browersfc-api/pkg/logger"
)

// ChatHandler serves the chat of a match, where visitors write without an account.
type ChatHandler struct {
	service *service.ChatDomainService
}

func NewChatHandler(service *service.ChatDomainService) *ChatHandler {
	return &ChatHandler{service: service}
}

// ReadChat godoc
// @Summary Read the chat of a match
// @Description Server-sent events: the last messages at the beginning, and then each change. It ends with the match.
// @Tags chat
// @ID readChat
// @Produce text/event-stream
// @Param id path int true "Match ID"
// @Success 200 {object} dto.ChatChangeResponse
// @Failure 404 {object} helper.AppError "Match not found"
// @Failure 409 {object} helper.AppError "The match is not on air or is not of the club"
// @Failure 429 {object} helper.AppError "Too many connections"
// @Router /matches/{id}/chat [get]
func (h *ChatHandler) ReadChat(c *gin.Context) {
	id, ok := readID(c, "match")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	current, changes, stop, err := h.service.Follow(ctx, id)
	cancel()
	if err != nil {
		writeDomainError(c, err, "match")
		return
	}
	defer stop()

	stream := newEventStream(c)
	if stream.send(httpMapper.ChatChangeToDTO(current)) {
		follow(c, stream, changes, func(change domain.ChatChange) any { return httpMapper.ChatChangeToDTO(change) })
	}
}

// PostMessage godoc
// @Summary Write in the chat of a match
// @Tags chat
// @ID postMessage
// @Accept json
// @Param id path int true "Match ID"
// @Param message body dto.PostMessageRequest true "Nickname, up to 20 characters, and text, up to 200"
// @Success 204 "No Content"
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 404 {object} helper.AppError "Match not found"
// @Failure 409 {object} helper.AppError "The chat is closed, or the author is muted, writes too fast or uses a reserved nickname"
// @Router /matches/{id}/chat [post]
func (h *ChatHandler) PostMessage(c *gin.Context) {
	id, ok := readID(c, "match")
	if !ok {
		return
	}
	var request dto.PostMessageRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid message"))
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.Post(ctx, id, middleware.ClientNetwork(c.ClientIP()), request.Nickname, request.Text); err != nil {
		writeDomainError(c, err, "message")
		return
	}
	c.Status(http.StatusNoContent)
}

// DeleteMessage godoc
// @Summary Delete a message of the chat
// @Tags chat
// @ID deleteMessage
// @Param id path int true "Match ID"
// @Param message_id path int true "Message ID"
// @Success 204 "No Content"
// @Failure 401 {object} helper.AppError "No valid session"
// @Failure 403 {object} helper.AppError "Only for administrators"
// @Failure 404 {object} helper.AppError "Message not found"
// @Router /admin/matches/{id}/chat/messages/{message_id} [delete]
// @Security BearerAuth
func (h *ChatHandler) DeleteMessage(c *gin.Context) {
	h.moderateMessage(c, "chat_message_deleted", h.service.Delete)
}

// MuteAuthor godoc
// @Summary Mute the author of a message
// @Description Delete all the messages of the author, who cannot write again in the match. It applies to the whole network of the author.
// @Tags chat
// @ID muteAuthor
// @Param id path int true "Match ID"
// @Param message_id path int true "Message ID"
// @Success 204 "No Content"
// @Failure 401 {object} helper.AppError "No valid session"
// @Failure 403 {object} helper.AppError "Only for administrators"
// @Failure 404 {object} helper.AppError "Message not found"
// @Router /admin/matches/{id}/chat/messages/{message_id}/mute [post]
// @Security BearerAuth
func (h *ChatHandler) MuteAuthor(c *gin.Context) {
	h.moderateMessage(c, "chat_author_muted", h.service.Mute)
}

func (h *ChatHandler) moderateMessage(c *gin.Context, event string, moderate func(matchID, messageID uint64) error) {
	id, ok := readID(c, "match")
	if !ok {
		return
	}
	messageID, ok := readPathID(c, "message_id", "message")
	if !ok {
		return
	}
	if err := moderate(id, messageID); err != nil {
		writeDomainError(c, err, "message")
		return
	}
	logger.Info(c, "Chat moderated", "event", event, "user_id", middleware.UserID(c), "match_id", id)
	c.Status(http.StatusNoContent)
}

// UnmuteAll godoc
// @Summary Let everybody write again
// @Tags chat
// @ID unmuteAll
// @Param id path int true "Match ID"
// @Success 204 "No Content"
// @Failure 401 {object} helper.AppError "No valid session"
// @Failure 403 {object} helper.AppError "Only for administrators"
// @Failure 404 {object} helper.AppError "Match not found"
// @Failure 409 {object} helper.AppError "The match is not on air or is not of the club"
// @Router /admin/matches/{id}/chat/mutes [delete]
// @Security BearerAuth
func (h *ChatHandler) UnmuteAll(c *gin.Context) {
	h.moderateRoom(c, "chat_unmuted", h.service.UnmuteAll)
}

// SetMode godoc
// @Summary Change how much the visitors can write
// @Tags chat
// @ID setChatMode
// @Accept json
// @Param id path int true "Match ID"
// @Param mode body dto.ChatModeRequest true "Open, slow (one message every 30 seconds) or closed"
// @Success 204 "No Content"
// @Failure 400 {object} helper.AppError "Invalid input"
// @Failure 401 {object} helper.AppError "No valid session"
// @Failure 403 {object} helper.AppError "Only for administrators"
// @Failure 404 {object} helper.AppError "Match not found"
// @Failure 409 {object} helper.AppError "The match is not on air or is not of the club"
// @Router /admin/matches/{id}/chat/mode [put]
// @Security BearerAuth
func (h *ChatHandler) SetMode(c *gin.Context) {
	var request dto.ChatModeRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		helper.WriteErrorResponse(c, helper.BuildValidationErrorFromBinding(err, "body", "Invalid mode"))
		return
	}
	h.moderateRoom(c, "chat_mode_changed", func(ctx context.Context, matchID uint64) error {
		return h.service.SetMode(ctx, matchID, domain.ChatMode(request.Mode))
	})
}

func (h *ChatHandler) moderateRoom(c *gin.Context, event string, moderate func(ctx context.Context, matchID uint64) error) {
	id, ok := readID(c, "match")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := moderate(ctx, id); err != nil {
		writeDomainError(c, err, "match")
		return
	}
	logger.Info(c, "Chat moderated", "event", event, "user_id", middleware.UserID(c), "match_id", id)
	c.Status(http.StatusNoContent)
}
