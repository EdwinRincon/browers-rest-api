package http

import (
	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/domain"
)

type StatisticsHTTPMapper struct{}

func NewStatisticsHTTPMapper() *StatisticsHTTPMapper {
	return &StatisticsHTTPMapper{}
}

func (m *StatisticsHTTPMapper) StandingsToDTO(standings []domain.Standing) []dto.StandingResponse {
	teamMapper := NewTeamHTTPMapper()
	result := make([]dto.StandingResponse, len(standings))
	for i := range standings {
		row := &standings[i]
		result[i] = dto.StandingResponse{
			Rank:           row.Rank,
			Team:           *teamMapper.DomainToShortDTO(&row.Team),
			Played:         row.Played,
			Wins:           row.Wins,
			Draws:          row.Draws,
			Losses:         row.Losses,
			GoalsFor:       row.GoalsFor,
			GoalsAgainst:   row.GoalsAgainst,
			GoalDifference: int(row.GoalsFor) - int(row.GoalsAgainst),
			Points:         row.Points,
		}
	}
	return result
}

func (m *StatisticsHTTPMapper) PlayerStatsToDTO(stats []domain.PlayerSeasonStats) []dto.PlayerSeasonStatsResponse {
	playerMapper, teamMapper := NewPlayerHTTPMapper(), NewTeamHTTPMapper()
	result := make([]dto.PlayerSeasonStatsResponse, len(stats))
	for i := range stats {
		result[i] = dto.PlayerSeasonStatsResponse{
			Player:       *playerMapper.DomainToShortDTO(&stats[i].Player),
			Team:         *teamMapper.DomainToShortDTO(&stats[i].Team),
			SquadNumber:  stats[i].SquadNumber,
			PlayerTotals: playerTotalsToDTO(stats[i].PlayerTotals),
		}
	}
	return result
}

// playerTotalsToDTO works because both types have the same fields.
func playerTotalsToDTO(totals domain.PlayerTotals) dto.PlayerTotals {
	return dto.PlayerTotals(totals)
}
