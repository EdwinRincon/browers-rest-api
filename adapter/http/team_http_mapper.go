package http

import (
	"time"

	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/domain"
)

type TeamHTTPMapper struct{}

func NewTeamHTTPMapper() *TeamHTTPMapper {
	return &TeamHTTPMapper{}
}

// DTO to Domain Conversions (HTTP layer)
func (m *TeamHTTPMapper) DTOToDomain(dto *dto.CreateTeamRequest) *domain.Team {
	if dto == nil {
		return nil
	}

	return &domain.Team{
		FullName:       dto.FullName,
		ShortName:      dto.ShortName,
		PrimaryColor:   dto.PrimaryColor,
		SecondaryColor: dto.SecondaryColor,
		Shield:         dto.Shield,
		IsClub:         dto.IsClub,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
}

// UpdateDTOToDomain applies the fields present in the request to a copy of the existing team.
func (m *TeamHTTPMapper) UpdateDTOToDomain(dto *dto.UpdateTeamRequest, existing *domain.Team) *domain.Team {
	if dto == nil || existing == nil {
		return nil
	}

	team := *existing // Create a copy

	if dto.FullName != nil {
		team.FullName = *dto.FullName
	}
	if dto.ShortName != nil {
		team.ShortName = *dto.ShortName
	}
	if dto.PrimaryColor != nil {
		team.PrimaryColor = *dto.PrimaryColor
	}
	if dto.SecondaryColor != nil {
		team.SecondaryColor = *dto.SecondaryColor
	}
	if dto.Shield != nil {
		team.Shield = *dto.Shield
	}
	if dto.IsClub != nil {
		team.IsClub = *dto.IsClub
	}

	return &team
}

func (m *TeamHTTPMapper) DomainToDTO(entity *domain.Team) *dto.TeamResponse {
	if entity == nil {
		return nil
	}

	return &dto.TeamResponse{
		ID:             entity.ID,
		FullName:       entity.FullName,
		ShortName:      entity.ShortName,
		PrimaryColor:   entity.PrimaryColor,
		SecondaryColor: entity.SecondaryColor,
		Shield:         entity.Shield,
		IsClub:         entity.IsClub,
		CreatedAt:      entity.CreatedAt,
		UpdatedAt:      entity.UpdatedAt,
	}
}

func (m *TeamHTTPMapper) DomainListToDTO(entities []domain.Team) []dto.TeamResponse {
	if entities == nil {
		return nil
	}

	result := make([]dto.TeamResponse, len(entities))
	for i, entity := range entities {
		response := m.DomainToDTO(&entity)
		if response != nil {
			result[i] = *response
		}
	}
	return result
}

func (m *TeamHTTPMapper) DomainToShortDTO(entity *domain.Team) *dto.TeamShort {
	if entity == nil {
		return nil
	}

	return &dto.TeamShort{
		ID:        entity.ID,
		FullName:  entity.FullName,
		ShortName: entity.ShortName,
	}
}
