package api

import (
	"github.com/EdwinRincon/browersfc-api/api/constants"
	"github.com/EdwinRincon/browersfc-api/api/handler"
	"github.com/EdwinRincon/browersfc-api/api/middleware"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/gin-gonic/gin"
)

// InitializeAuthRoutes registers the logins, the invitations and the passkeys of the current user.
func InitializeAuthRoutes(r *gin.Engine, authHandler *handler.AuthHandler, authService *service.AuthenticationDomainService) {
	api := r.Group(constants.APIBasePath)
	authRequired := middleware.JwtAuthMiddleware(authService)
	recentLogin := middleware.RecentLoginMiddleware()

	auth := api.Group("/auth")
	{
		auth.POST("/login/begin", authHandler.BeginLogin)
		auth.POST("/login/finish", authHandler.FinishLogin)
		auth.POST("/invitations/begin", authHandler.BeginInvitation)
		auth.POST("/invitations/finish", authHandler.FinishInvitation)
		auth.POST("/reauthentication/begin", authRequired, authHandler.BeginReauthentication)
		auth.POST("/logout", authRequired, authHandler.Logout)
	}

	passkeys := api.Group("/users/me/passkeys", authRequired)
	{
		passkeys.GET("", authHandler.GetPasskeys)
		passkeys.POST("/begin", recentLogin, authHandler.BeginAddPasskey)
		passkeys.POST("/finish", recentLogin, authHandler.FinishAddPasskey)
		passkeys.DELETE("/:id", recentLogin, authHandler.DeletePasskey)
	}

	api.POST("/admin/users/:id/invitation",
		authRequired, middleware.RBACMiddleware(domain.RoleAdmin), recentLogin, authHandler.CreateInvitation)
}
