package http

import (
	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/domain"
)

// RoleHTTPMapper handles HTTP layer conversions for Role entity
type RoleHTTPMapper struct{}

func NewRoleHTTPMapper() *RoleHTTPMapper {
	return &RoleHTTPMapper{}
}

// DomainToDTO converts a domain.Role to RoleResponse DTO
func (m *RoleHTTPMapper) DomainToDTO(role *domain.Role) *dto.RoleResponse {
	if role == nil {
		return nil
	}

	return &dto.RoleResponse{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
		CreatedAt:   role.CreatedAt,
		UpdatedAt:   role.UpdatedAt,
	}
}

// DomainToShortDTO converts a domain.Role to RoleShort DTO
func (m *RoleHTTPMapper) DomainToShortDTO(role *domain.Role) *dto.RoleShort {
	if role == nil {
		return nil
	}

	return &dto.RoleShort{
		ID:   role.ID,
		Name: role.Name,
	}
}

// DomainListToDTO converts a slice of domain.Role to RoleResponse DTOs
func (m *RoleHTTPMapper) DomainListToDTO(roles []domain.Role) []dto.RoleResponse {
	roleResponses := make([]dto.RoleResponse, len(roles))
	for i, role := range roles {
		if response := m.DomainToDTO(&role); response != nil {
			roleResponses[i] = *response
		}
	}
	return roleResponses
}
