package service

import (
	"context"
	"fmt"

	"github.com/EdwinRincon/browersfc-api/domain"
)

type RoleDomainService struct {
	roleRepository domain.RoleRepository
}

func NewRoleDomainService(roleRepository domain.RoleRepository) *RoleDomainService {
	return &RoleDomainService{
		roleRepository: roleRepository,
	}
}

// GetRoleByID retrieves a role by its ID with domain logic.
func (s *RoleDomainService) GetRoleByID(ctx context.Context, id uint64) (*domain.Role, error) {
	if id == 0 {
		return nil, domain.ErrInvalidData
	}

	domainRole, err := s.roleRepository.GetRoleByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get role: %w", err)
	}
	if domainRole == nil {
		return nil, domain.ErrRecordNotFound
	}

	return domainRole, nil
}

// GetRoleByName retrieves a role by its name with domain logic.
func (s *RoleDomainService) GetRoleByName(ctx context.Context, name string) (*domain.Role, error) {
	if name == "" {
		return nil, domain.ErrInvalidData
	}

	domainRole, err := s.roleRepository.GetRoleByName(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("failed to get role by name: %w", err)
	}
	if domainRole == nil {
		return nil, domain.ErrRecordNotFound
	}

	return domainRole, nil
}

// GetPaginatedRoles retrieves paginated roles with domain conversion.
func (s *RoleDomainService) GetPaginatedRoles(ctx context.Context, sort string, order string, page int, pageSize int) ([]*domain.Role, int64, error) {

	if page < 0 {
		page = 0
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// Default sorting
	if sort == "" {
		sort = "name"
	}
	if order != "asc" && order != "desc" {
		order = "asc"
	}

	domainRoles, total, err := s.roleRepository.GetPaginatedRoles(ctx, sort, order, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get paginated roles: %w", err)
	}

	// Convert slice to slice of pointers
	domainRolePointers := make([]*domain.Role, len(domainRoles))
	for i := range domainRoles {
		domainRolePointers[i] = &domainRoles[i]
	}

	return domainRolePointers, total, nil
}
