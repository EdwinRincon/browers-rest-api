package http

import (
	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/domain"
)

type MatchPlayerHTTPMapper struct{}

func NewMatchPlayerHTTPMapper() *MatchPlayerHTTPMapper {
	return &MatchPlayerHTTPMapper{}
}

func (m *MatchPlayerHTTPMapper) DTOListToDomain(requests []dto.MatchPlayerRequest) []domain.MatchPlayer {
	players := make([]domain.MatchPlayer, len(requests))
	for i, request := range requests {
		players[i] = domain.MatchPlayer{
			PlayerID:      request.PlayerID,
			TeamID:        request.TeamID,
			Position:      request.Position,
			Starting:      request.Starting,
			MinutesPlayed: request.MinutesPlayed,
			Goals:         request.Goals,
			Assists:       request.Assists,
			Saves:         request.Saves,
			YellowCards:   request.YellowCards,
			RedCards:      request.RedCards,
			Rating:        request.Rating,
		}
	}
	return players
}

func (m *MatchPlayerHTTPMapper) DomainListToDTO(entities []domain.MatchPlayer) []dto.MatchPlayerResponse {
	playerMapper := NewPlayerHTTPMapper()
	result := make([]dto.MatchPlayerResponse, len(entities))
	for i, entity := range entities {
		result[i] = dto.MatchPlayerResponse{
			TeamID:        entity.TeamID,
			Position:      entity.Position,
			Starting:      entity.Starting,
			MinutesPlayed: entity.MinutesPlayed,
			Goals:         entity.Goals,
			Assists:       entity.Assists,
			Saves:         entity.Saves,
			YellowCards:   entity.YellowCards,
			RedCards:      entity.RedCards,
			Rating:        entity.Rating,
		}
		if player := playerMapper.DomainToShortDTO(entity.Player); player != nil {
			result[i].Player = *player
		}
	}
	return result
}
