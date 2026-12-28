package persistence

import (
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
)

type PlayerPersistenceMapper struct{}

func NewPlayerPersistenceMapper() *PlayerPersistenceMapper {
	return &PlayerPersistenceMapper{}
}

// Domain to Model Conversions (Infrastructure layer)
func (m *PlayerPersistenceMapper) DomainToModel(entity *domain.Player) *model.Player {
	if entity == nil {
		return nil
	}

	return &model.Player{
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

func (m *PlayerPersistenceMapper) ModelToDomain(model *model.Player) *domain.Player {
	if model == nil {
		return nil
	}

	return &domain.Player{
		ID:               model.ID,
		NickName:         model.NickName,
		Height:           model.Height,
		Country:          model.Country,
		SecondaryCountry: model.SecondaryCountry,
		Foot:             model.Foot,
		BirthDate:        model.BirthDate,
		Position:         model.Position,
		Injured:          model.Injured,
		CareerSummary:    model.CareerSummary,
		CreatedAt:        model.CreatedAt,
		UpdatedAt:        model.UpdatedAt,
	}
}

func (m *PlayerPersistenceMapper) ModelListToDomain(models []model.Player) []domain.Player {
	if models == nil {
		return nil
	}

	result := make([]domain.Player, len(models))
	for i, model := range models {
		domain := m.ModelToDomain(&model)
		if domain != nil {
			result[i] = *domain
		}
	}
	return result
}
