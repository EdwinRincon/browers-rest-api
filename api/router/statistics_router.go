package api

import (
	"github.com/EdwinRincon/browersfc-api/api/constants"
	"github.com/EdwinRincon/browersfc-api/api/handler"
	"github.com/gin-gonic/gin"
)

// InitializeStatisticsRoutes adds the public pages of results: they hold no personal data.
func InitializeStatisticsRoutes(r *gin.Engine, statisticsHandler *handler.StatisticsHandler) {
	api := r.Group(constants.APIBasePath)
	api.GET("/seasons/:id/standings", statisticsHandler.GetStandings)
	api.GET("/seasons/:id/player-stats", statisticsHandler.GetPlayerStats)
	api.GET("/club/squad", statisticsHandler.GetClubSquad)
}
