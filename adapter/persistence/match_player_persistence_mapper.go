package persistence

import (
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
)

type MatchPlayerPersistenceMapper struct{}

func NewMatchPlayerPersistenceMapper() *MatchPlayerPersistenceMapper {
	return &MatchPlayerPersistenceMapper{}
}

func (m *MatchPlayerPersistenceMapper) DomainToModel(entity *domain.MatchPlayer) *model.MatchPlayer {
	return &model.MatchPlayer{
		MatchID:     entity.MatchID,
		PlayerID:    entity.PlayerID,
		Position:    entity.Position,
		Starting:    entity.Starting,
		Goals:       entity.Goals,
		Assists:     entity.Assists,
		Saves:       entity.Saves,
		YellowCards: entity.YellowCards,
		RedCards:    entity.RedCards,
		Rating:      entity.Rating,
	}
}

func (m *MatchPlayerPersistenceMapper) ModelToDomain(model *model.MatchPlayer) *domain.MatchPlayer {
	return &domain.MatchPlayer{
		MatchID:     model.MatchID,
		PlayerID:    model.PlayerID,
		Position:    model.Position,
		Starting:    model.Starting,
		Goals:       model.Goals,
		Assists:     model.Assists,
		Saves:       model.Saves,
		YellowCards: model.YellowCards,
		RedCards:    model.RedCards,
		Rating:      model.Rating,
		Player:      NewPlayerPersistenceMapper().ModelToDomain(model.Player),
	}
}
