package api

import (
	"github.com/gin-gonic/gin"

	"github.com/EdwinRincon/browersfc-api/api/constants"
	"github.com/EdwinRincon/browersfc-api/api/handler"
	"github.com/EdwinRincon/browersfc-api/api/middleware"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/domain/service"
)

func InitializeBroadcastRoutes(r *gin.Engine, broadcastHandler *handler.BroadcastHandler, authService *service.AuthenticationDomainService) {
	api := r.Group(constants.APIBasePath)
	{
		api.POST("/cameras/:id/viewers", broadcastHandler.WatchCamera)
		api.PUT("/viewers/:viewer_id/answer", broadcastHandler.AnswerCamera)
		api.PUT("/viewers/:viewer_id", broadcastHandler.KeepWatching)
		api.DELETE("/viewers/:viewer_id", broadcastHandler.StopWatching)

		// Any member of the team can use a camera, not only the administrators
		team := api.Group("")
		team.Use(middleware.JwtAuthMiddleware(authService), middleware.RBACMiddleware(domain.RoleAdmin, domain.RoleTeam))
		{
			team.POST("/matches/:id/cameras", broadcastHandler.OpenCamera)
			team.DELETE("/cameras/:id", broadcastHandler.CloseCamera)
		}
	}
}
