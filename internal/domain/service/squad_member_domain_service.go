package service

import (
	"context"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// SquadMemberDomainService implements business logic for the squad of the club in each season.
type SquadMemberDomainService struct {
	squadMemberRepository domain.SquadMemberRepository
}

func NewSquadMemberDomainService(squadMemberRepository domain.SquadMemberRepository) *SquadMemberDomainService {
	return &SquadMemberDomainService{squadMemberRepository: squadMemberRepository}
}

// CreateSquadMember adds a player to a squad. It returns ErrInvalidData when the player or
// the season do not exist.
func (s *SquadMemberDomainService) CreateSquadMember(ctx context.Context, squadMember *domain.SquadMember) (*domain.SquadMember, error) {
	if !squadMember.IsValid() {
		return nil, domain.ErrInvalidData
	}
	if err := s.squadMemberRepository.Create(ctx, squadMember); err != nil {
		return nil, err
	}
	return s.GetSquadMemberByID(ctx, squadMember.ID)
}

func (s *SquadMemberDomainService) GetSquadMemberByID(ctx context.Context, id uint64) (*domain.SquadMember, error) {
	squadMember, err := s.squadMemberRepository.GetSquadMemberByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if squadMember == nil {
		return nil, domain.ErrRecordNotFound
	}
	return squadMember, nil
}

func (s *SquadMemberDomainService) GetPaginatedSquadMembers(ctx context.Context, seasonID *uint64, sort string, order string, page int, pageSize int) ([]domain.SquadMember, int64, error) {
	return s.squadMemberRepository.GetPaginatedSquadMembers(ctx, seasonID, sort, order, page, pageSize)
}

// UpdateSquadNumber changes or removes the number of a player in a squad.
func (s *SquadMemberDomainService) UpdateSquadNumber(ctx context.Context, id uint64, squadNumber *uint8) (*domain.SquadMember, error) {
	squadMember, err := s.GetSquadMemberByID(ctx, id)
	if err != nil {
		return nil, err
	}
	squadMember.SquadNumber = squadNumber
	if !squadMember.IsValid() {
		return nil, domain.ErrInvalidData
	}
	if err := s.squadMemberRepository.UpdateSquadMember(ctx, squadMember); err != nil {
		return nil, err
	}
	return squadMember, nil
}

func (s *SquadMemberDomainService) DeleteSquadMember(ctx context.Context, id uint64) error {
	if _, err := s.GetSquadMemberByID(ctx, id); err != nil {
		return err
	}
	return s.squadMemberRepository.DeleteSquadMember(ctx, id)
}
