package handler

import (
	"context"
	"net/http"
	"time"

	httpMapper "github.com/EdwinRincon/browersfc-api/adapter/http"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/helper"
	domainservice "github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/gin-gonic/gin"
)

// StatisticsHandler serves what is calculated from the matches.
type StatisticsHandler struct {
	StatisticsDomainService *domainservice.StatisticsDomainService
	StatisticsMapper        *httpMapper.StatisticsHTTPMapper
}

func NewStatisticsHandler(statisticsDomainService *domainservice.StatisticsDomainService) *StatisticsHandler {
	return &StatisticsHandler{
		StatisticsDomainService: statisticsDomainService,
		StatisticsMapper:        httpMapper.NewStatisticsHTTPMapper(),
	}
}

// GetStandings godoc
// @Summary Get the standings of a season
// @Description Calculate the table from the completed matches: by points, goal difference and goals scored.
// @Tags statistics
// @Produce json
// @Param id path int true "Season ID"
// @Success 200 {object} helper.AppSuccess{data=[]dto.StandingResponse}
// @Failure 404 {object} helper.AppError "Season not found"
// @Router /seasons/{id}/standings [get]
func (h *StatisticsHandler) GetStandings(c *gin.Context) {
	id, ok := readID(c, "season")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	standings, err := h.StatisticsDomainService.GetStandings(ctx, id)
	if err != nil {
		writeDomainError(c, err, "season")
		return
	}
	helper.WriteSuccessResponse(c, http.StatusOK, h.StatisticsMapper.StandingsToDTO(standings), "Standings calculated successfully")
}

// GetPlayerStats godoc
// @Summary Get the player statistics of a season
// @Description Add up the matches in play and completed of every player of the squads.
// @Tags statistics
// @Produce json
// @Param id path int true "Season ID"
// @Param team_id query int false "Team ID"
// @Param page query int false "Page number" default(0)
// @Param pageSize query int false "Page size" default(10)
// @Param sort query string false "Sort field" default(goals)
// @Param order query string false "Sort order" Enums(asc, desc) default(desc)
// @Success 200 {object} helper.AppSuccess{data=helper.PaginatedResponse{items=[]dto.PlayerSeasonStatsResponse, totalCount=int}}
// @Failure 404 {object} helper.AppError "Season not found"
// @Router /seasons/{id}/player-stats [get]
func (h *StatisticsHandler) GetPlayerStats(c *gin.Context) {
	id, ok := readID(c, "season")
	if !ok {
		return
	}
	teamID, ok := readFilterID(c, "team_id")
	if !ok {
		return
	}
	params := readListParams(c, "goals", "desc")
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	filter := domain.PlayerStatsFilter{SeasonID: id, TeamID: teamID}
	stats, total, err := h.StatisticsDomainService.GetPlayerStats(ctx, filter, params.sort, params.order, params.page, params.pageSize)
	if err != nil {
		writeDomainError(c, err, "season")
		return
	}
	response := helper.PaginatedResponse{Items: h.StatisticsMapper.PlayerStatsToDTO(stats), TotalCount: total}
	helper.WriteSuccessResponse(c, http.StatusOK, response, "Player statistics calculated successfully")
}

// GetClubSquad godoc
// @Summary Get the squad of the club
// @Description Retrieve the players of the club in the current season, by squad number.
// @Tags club
// @Produce json
// @Success 200 {object} helper.AppSuccess{data=[]dto.PlayerSeasonStatsResponse}
// @Router /club/squad [get]
func (h *StatisticsHandler) GetClubSquad(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	squad, err := h.StatisticsDomainService.GetClubSquad(ctx)
	if err != nil {
		helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		return
	}
	helper.WriteSuccessResponse(c, http.StatusOK, h.StatisticsMapper.PlayerStatsToDTO(squad), "Squad retrieved successfully")
}
