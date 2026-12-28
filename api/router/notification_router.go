package api

import (
	"github.com/gin-gonic/gin"

	"github.com/EdwinRincon/browersfc-api/api/constants"
	"github.com/EdwinRincon/browersfc-api/api/handler"
)

func InitializeNotificationRoutes(r *gin.Engine, notificationHandler *handler.NotificationHandler) {
	notifications := r.Group(constants.APIBasePath + "/notifications")
	{
		notifications.GET("/key", notificationHandler.GetKey)
		notifications.POST("/subscriptions", notificationHandler.Subscribe)
		notifications.DELETE("/subscriptions", notificationHandler.Unsubscribe)
	}
}
