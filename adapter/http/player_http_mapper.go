package http

import (
	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/domain"
)

type PlayerHTTPMapper struct{}

func NewPlayerHTTPMapper() *PlayerHTTPMapper {
	return &PlayerHTTPMapper{}
}

// DTO to Domain Conversions (HTTP layer)
func (m *PlayerHTTPMapper) DTOToDomain(dto *dto.CreatePlayerRequest) *domain.Player {
	if dto == nil {
		return nil
	}

	return &domain.Player{
		NickName:         dto.NickName,
		Height:           dto.Height,
		Country:          dto.Country,
		SecondaryCountry: dto.SecondaryCountry,
		Foot:             dto.Foot,
		BirthDate:        dto.BirthDate,
		Position:         dto.Position,
		Injured:          dto.Injured,
		CareerSummary:    dto.CareerSummary,
	}
}

// UpdateDTOToDomain applies the fields present in the request to a copy of the existing player.
func (m *PlayerHTTPMapper) UpdateDTOToDomain(dto *dto.UpdatePlayerRequest, existing *domain.Player) *domain.Player {
	if dto == nil || existing == nil {
		return nil
	}

	player := *existing // Create a copy

	if dto.NickName != nil {
		player.NickName = *dto.NickName
	}
	if dto.Height != nil {
		player.Height = *dto.Height
	}
	if dto.Country != nil {
		player.Country = *dto.Country
	}
	if dto.SecondaryCountry != nil {
		player.SecondaryCountry = *dto.SecondaryCountry
	}
	if dto.Foot != nil {
		player.Foot = *dto.Foot
	}
	if dto.BirthDate.Set {
		player.BirthDate = dto.BirthDate.Value
	}
	if dto.Position != nil {
		player.Position = *dto.Position
	}
	if dto.Injured != nil {
		player.Injured = *dto.Injured
	}
	if dto.CareerSummary != nil {
		player.CareerSummary = *dto.CareerSummary
	}

	return &player
}

func (m *PlayerHTTPMapper) DomainToDTO(entity *domain.Player) *dto.PlayerResponse {
	if entity == nil {
		return nil
	}

	return &dto.PlayerResponse{
		ID:               entity.ID,
		NickName:         entity.NickName,
		Height:           entity.Height,
		Country:          entity.Country,
		SecondaryCountry: entity.SecondaryCountry,
		Foot:             entity.Foot,
		BirthDate:        entity.BirthDate,
		Position:         entity.Position,
		Injured:          entity.Injured,
		CareerSummary:    entity.CareerSummary,
		CreatedAt:        entity.CreatedAt,
		UpdatedAt:        entity.UpdatedAt,
	}
}

func (m *PlayerHTTPMapper) DomainListToDTO(entities []domain.Player) []dto.PlayerResponse {
	if entities == nil {
		return nil
	}

	result := make([]dto.PlayerResponse, len(entities))
	for i, entity := range entities {
		response := m.DomainToDTO(&entity)
		if response != nil {
			result[i] = *response
		}
	}
	return result
}

// DomainToPublicDTO joins the data of a player that visitors can see with the career
func (m *PlayerHTTPMapper) DomainToPublicDTO(entity *domain.Player, career *domain.PlayerCareer) *dto.PublicPlayerResponse {
	if entity == nil || career == nil {
		return nil
	}

	return &dto.PublicPlayerResponse{
		ID:               entity.ID,
		NickName:         entity.NickName,
		Height:           entity.Height,
		Country:          entity.Country,
		SecondaryCountry: entity.SecondaryCountry,
		Foot:             entity.Foot,
		Position:         entity.Position,
		CareerSummary:    entity.CareerSummary,
		SquadNumber:      career.SquadNumber,
		PlayerTotals:     playerTotalsToDTO(career.PlayerTotals),
	}
}

// DomainToShortDTO converts a domain.Player to PlayerShort DTO
// Used for operations that need basic player information
func (m *PlayerHTTPMapper) DomainToShortDTO(entity *domain.Player) *dto.PlayerShort {
	if entity == nil {
		return nil
	}

	return &dto.PlayerShort{
		ID:       entity.ID,
		NickName: entity.NickName,
		Position: entity.Position,
	}
}
