package api

import (
	"github.com/EdwinRincon/browersfc-api/api/constants"
	"github.com/EdwinRincon/browersfc-api/api/handler"
	"github.com/EdwinRincon/browersfc-api/api/middleware"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/gin-gonic/gin"
)

func InitializeSquadMemberRoutes(r *gin.Engine, squadMemberHandler *handler.SquadMemberHandler, authService *service.AuthenticationDomainService) {
	api := r.Group(constants.APIBasePath)

	// All authenticated routes
	authenticatedRoutes := api.Group("")
	authenticatedRoutes.Use(middleware.JwtAuthMiddleware(authService))
	{
		// squad-member operations
		squadMembers := authenticatedRoutes.Group("/squad-members")
		{
			squadMembers.GET("", squadMemberHandler.GetPaginatedSquadMembers)
			squadMembers.GET("/:id", squadMemberHandler.GetSquadMemberByID)
		}

	}

	// Admin-only
	adminRoutes := api.Group("/admin")
	adminRoutes.Use(middleware.JwtAuthMiddleware(authService), middleware.RBACMiddleware(domain.RoleAdmin))
	{
		admin := adminRoutes.Group("/squad-members")
		{
			admin.POST("", squadMemberHandler.CreateSquadMember)
			admin.PUT("/:id", squadMemberHandler.UpdateSquadMember)
			admin.DELETE("/:id", squadMemberHandler.DeleteSquadMember)
		}
	}
}
