package api

import (
	"github.com/gin-gonic/gin"

	"github.com/EdwinRincon/browersfc-api/api/constants"
	"github.com/EdwinRincon/browersfc-api/api/handler"
	"github.com/EdwinRincon/browersfc-api/api/middleware"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/domain/service"
)

func InitializeChatRoutes(r *gin.Engine, chatHandler *handler.ChatHandler, authService *service.AuthenticationDomainService) {
	api := r.Group(constants.APIBasePath)
	{
		api.GET("/matches/:id/chat", middleware.StreamLimitMiddleware(), chatHandler.ReadChat)
		api.POST("/matches/:id/chat", chatHandler.PostMessage)

		admin := api.Group("/admin/matches/:id/chat")
		admin.Use(middleware.JwtAuthMiddleware(authService), middleware.RBACMiddleware(domain.RoleAdmin))
		{
			admin.DELETE("/messages/:message_id", chatHandler.DeleteMessage)
			admin.POST("/messages/:message_id/mute", chatHandler.MuteAuthor)
			admin.DELETE("/mutes", chatHandler.UnmuteAll)
			admin.PUT("/mode", chatHandler.SetMode)
		}
	}
}
