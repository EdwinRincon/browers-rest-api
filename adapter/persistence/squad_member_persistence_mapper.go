package persistence

import (
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
)

type SquadMemberPersistenceMapper struct{}

func NewSquadMemberPersistenceMapper() *SquadMemberPersistenceMapper {
	return &SquadMemberPersistenceMapper{}
}

// Domain to Model Conversions (Infrastructure layer)
func (m *SquadMemberPersistenceMapper) DomainToModel(entity *domain.SquadMember) *model.SquadMember {
	if entity == nil {
		return nil
	}

	return &model.SquadMember{
		ID:          entity.ID,
		PlayerID:    entity.PlayerID,
		SeasonID:    entity.SeasonID,
		SquadNumber: entity.SquadNumber,
		CreatedAt:   entity.CreatedAt,
		UpdatedAt:   entity.UpdatedAt,
	}
}

func (m *SquadMemberPersistenceMapper) ModelToDomain(model *model.SquadMember) *domain.SquadMember {
	if model == nil {
		return nil
	}

	var player *domain.Player
	if model.Player != nil {
		playerMapper := NewPlayerPersistenceMapper()
		player = playerMapper.ModelToDomain(model.Player)
	}

	var season *domain.Season
	if model.Season != nil {
		seasonMapper := NewSeasonPersistenceMapper()
		season = seasonMapper.ModelToDomain(model.Season)
	}

	return &domain.SquadMember{
		ID:          model.ID,
		PlayerID:    model.PlayerID,
		SeasonID:    model.SeasonID,
		Player:      player,
		Season:      season,
		SquadNumber: model.SquadNumber,
		CreatedAt:   model.CreatedAt,
		UpdatedAt:   model.UpdatedAt,
	}
}

func (m *SquadMemberPersistenceMapper) ModelListToDomain(models []model.SquadMember) []domain.SquadMember {
	if models == nil {
		return nil
	}

	domains := make([]domain.SquadMember, len(models))
	for i, model := range models {
		domain := m.ModelToDomain(&model)
		if domain != nil {
			domains[i] = *domain
		}
	}

	return domains
}
