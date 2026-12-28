package api

import (
	"github.com/EdwinRincon/browersfc-api/api/constants"
	"github.com/EdwinRincon/browersfc-api/api/handler"
	"github.com/EdwinRincon/browersfc-api/api/middleware"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/gin-gonic/gin"
)

func InitializeTeamRoutes(r *gin.Engine, teamHandler *handler.TeamHandler, authService *service.AuthenticationDomainService) {
	api := r.Group(constants.APIBasePath)

	// Authenticated user routes
	api.GET("/club", teamHandler.GetClub)

	teams := api.Group("/teams")
	teams.Use(middleware.JwtAuthMiddleware(authService))
	{
		teams.GET("", teamHandler.GetPaginatedTeams)
		teams.GET("/:id", teamHandler.GetTeamByID)
	}

	// Admin-only routes
	adminTeams := api.Group("/admin/teams")
	adminTeams.Use(middleware.JwtAuthMiddleware(authService), middleware.RBACMiddleware(domain.RoleAdmin))
	{
		adminTeams.POST("", teamHandler.CreateTeam)
		adminTeams.PUT("/:id", teamHandler.UpdateTeam)
		adminTeams.DELETE("/:id", teamHandler.DeleteTeam)
	}
}
