package http

import (
	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/domain"
)

type SquadMemberHTTPMapper struct{}

func NewSquadMemberHTTPMapper() *SquadMemberHTTPMapper {
	return &SquadMemberHTTPMapper{}
}

// DTO to Domain Conversions (HTTP layer)
func (m *SquadMemberHTTPMapper) DTOToDomain(dto *dto.CreateSquadMemberRequest) *domain.SquadMember {
	if dto == nil {
		return nil
	}

	return &domain.SquadMember{
		PlayerID:    dto.PlayerID,
		SeasonID:    dto.SeasonID,
		SquadNumber: dto.SquadNumber,
	}
}

func (m *SquadMemberHTTPMapper) DomainToDTO(entity *domain.SquadMember) *dto.SquadMemberResponse {
	if entity == nil {
		return nil
	}

	response := &dto.SquadMemberResponse{
		ID:          entity.ID,
		SquadNumber: entity.SquadNumber,
		CreatedAt:   entity.CreatedAt,
		UpdatedAt:   entity.UpdatedAt,
	}

	// Map related entities if present
	if entity.Player != nil {
		playerMapper := NewPlayerHTTPMapper()
		playerShort := playerMapper.DomainToShortDTO(entity.Player)
		if playerShort != nil {
			response.Player = *playerShort
		}
	}

	if entity.Season != nil {
		seasonMapper := NewSeasonHTTPMapper()
		seasonShort := seasonMapper.DomainToShortDTO(entity.Season)
		if seasonShort != nil {
			response.Season = *seasonShort
		}
	}

	return response
}

func (m *SquadMemberHTTPMapper) DomainListToDTO(entities []domain.SquadMember) []dto.SquadMemberResponse {
	if entities == nil {
		return nil
	}

	result := make([]dto.SquadMemberResponse, len(entities))
	for i, entity := range entities {
		response := m.DomainToDTO(&entity)
		if response != nil {
			result[i] = *response
		}
	}
	return result
}
