package http

import (
	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/domain"
)

type LiveMatchHTTPMapper struct {
	players *PlayerHTTPMapper
}

func NewLiveMatchHTTPMapper() *LiveMatchHTTPMapper {
	return &LiveMatchHTTPMapper{players: NewPlayerHTTPMapper()}
}

func (m *LiveMatchHTTPMapper) DomainToDTO(live *domain.LiveMatch) dto.LiveMatchResponse {
	return dto.LiveMatchResponse{
		Status:    live.Match.Status,
		HomeGoals: live.Match.HomeGoals,
		AwayGoals: live.Match.AwayGoals,
		Goals:     m.GoalsToDTO(live.Goals),
		Cameras:   m.camerasToDTO(live.Cameras),
	}
}

func (m *LiveMatchHTTPMapper) camerasToDTO(cameras []domain.Broadcast) []dto.CameraResponse {
	response := make([]dto.CameraResponse, len(cameras))
	for i, camera := range cameras {
		response[i] = dto.CameraResponse{ID: camera.ID, Name: camera.Name}
	}
	return response
}

func (m *LiveMatchHTTPMapper) GoalsToDTO(goals []domain.Goal) []dto.GoalResponse {
	response := make([]dto.GoalResponse, len(goals))
	for i, goal := range goals {
		response[i] = dto.GoalResponse{
			ID: goal.ID, TeamID: goal.TeamID, ScoredAt: goal.ScoredAt, Player: m.players.DomainToShortDTO(goal.Player),
		}
	}
	return response
}
