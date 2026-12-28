package api

import (
	"github.com/EdwinRincon/browersfc-api/api/constants"
	"github.com/EdwinRincon/browersfc-api/api/handler"
	"github.com/EdwinRincon/browersfc-api/api/middleware"
	"github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/gin-gonic/gin"
)

func InitializePlayerTeamRoutes(r *gin.Engine, playerTeamHandler *handler.PlayerTeamHandler, authService *service.AuthenticationDomainService) {
	api := r.Group(constants.APIBasePath)

	// All authenticated routes
	authenticatedRoutes := api.Group("")
	authenticatedRoutes.Use(middleware.JwtAuthMiddleware(authService))
	{
		// player-team operations
		playerTeams := authenticatedRoutes.Group("/player-teams")
		{
			playerTeams.GET("", playerTeamHandler.GetPaginatedPlayerTeams)
			playerTeams.GET("/:id", playerTeamHandler.GetPlayerTeamByID)
		}

	}

	// Admin-only
	adminRoutes := api.Group("/admin")
	adminRoutes.Use(middleware.JwtAuthMiddleware(authService), middleware.RBACMiddleware(constants.RoleAdmin))
	{
		admin := adminRoutes.Group("/player-teams")
		{
			admin.POST("", playerTeamHandler.CreatePlayerTeam)
			admin.PUT("/:id", playerTeamHandler.UpdatePlayerTeam)
			admin.DELETE("/:id", playerTeamHandler.DeletePlayerTeam)
		}
	}
}
