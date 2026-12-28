package api

import (
	"github.com/gin-gonic/gin"

	"github.com/EdwinRincon/browersfc-api/api/constants"
	"github.com/EdwinRincon/browersfc-api/api/handler"
	"github.com/EdwinRincon/browersfc-api/api/middleware"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/domain/service"
)

func InitializeLiveMatchRoutes(r *gin.Engine, liveHandler *handler.LiveMatchHandler, authService *service.AuthenticationDomainService) {
	api := r.Group(constants.APIBasePath)
	{
		match := api.Group("/matches/:id")
		{
			match.GET("/goals", liveHandler.GetGoals)
			match.GET("/live", middleware.StreamLimitMiddleware(), liveHandler.Stream)
		}

		admin := api.Group("/admin/matches/:id")
		admin.Use(middleware.JwtAuthMiddleware(authService), middleware.RBACMiddleware(domain.RoleAdmin))
		{
			admin.POST("/start", liveHandler.StartMatch)
			admin.POST("/finish", liveHandler.FinishMatch)
			admin.POST("/goals", liveHandler.AddGoal)
			admin.DELETE("/goals/last", liveHandler.UndoLastGoal)
		}
	}
}
