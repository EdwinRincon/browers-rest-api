package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/EdwinRincon/browersfc-api/adapter/persistence"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SeasonRepositoryImpl struct {
	db     *gorm.DB
	mapper *persistence.SeasonPersistenceMapper
}

func NewSeasonRepository(db *gorm.DB) domain.SeasonRepository {
	return &SeasonRepositoryImpl{
		db:     db,
		mapper: persistence.NewSeasonPersistenceMapper(),
	}
}

func (sr *SeasonRepositoryImpl) CreateSeason(ctx context.Context, season *domain.Season) error {
	// Convert domain to model for persistence
	modelSeason := sr.mapper.DomainToModel(season)

	err := sr.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// If this season is set as current, make sure no other season is current
		if modelSeason.IsCurrent {
			if err := clearCurrentSeasons(tx); err != nil {
				return err
			}
		}
		if err := tx.Create(modelSeason).Error; err != nil {
			return fmt.Errorf("failed to create season: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	*season = *sr.mapper.ModelToDomain(modelSeason)
	return nil
}

// clearCurrentSeasons sets IsCurrent=false for all seasons. It must run in a
// transaction: it first locks every season row, in a fixed order, so concurrent
// changes of the current season run one after another.
func clearCurrentSeasons(tx *gorm.DB) error {
	var ids []uint64
	err := tx.Model(&model.Season{}).
		Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).
		Order("id").
		Pluck("id", &ids).Error
	if err != nil {
		return fmt.Errorf("failed to lock seasons: %w", err)
	}

	err = tx.Model(&model.Season{}).Where("is_current = ?", true).Update("is_current", false).Error
	if err != nil {
		return fmt.Errorf("failed to clear current season flag: %w", err)
	}
	return nil
}

func (sr *SeasonRepositoryImpl) GetSeasonByID(ctx context.Context, id uint64) (*domain.Season, error) {
	var season model.Season
	result := sr.db.WithContext(ctx).
		Where(whereID, id).
		First(&season)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if result.Error != nil {
		return nil, fmt.Errorf("error getting season by ID: %w", result.Error)
	}

	// Convert model to domain
	return sr.mapper.ModelToDomain(&season), nil
}

func (sr *SeasonRepositoryImpl) GetSeasonByYear(ctx context.Context, year uint16) (*domain.Season, error) {
	var season model.Season
	result := sr.db.WithContext(ctx).
		Where("year = ?", year).
		First(&season)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if result.Error != nil {
		return nil, fmt.Errorf("error getting season by year: %w", result.Error)
	}

	// Convert model to domain
	return sr.mapper.ModelToDomain(&season), nil
}

func (sr *SeasonRepositoryImpl) GetCurrentSeason(ctx context.Context) (*domain.Season, error) {
	var season model.Season
	result := sr.db.WithContext(ctx).
		Where("is_current = ?", true).
		First(&season)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if result.Error != nil {
		return nil, fmt.Errorf("error getting current season: %w", result.Error)
	}

	// Convert model to domain
	return sr.mapper.ModelToDomain(&season), nil
}

func (sr *SeasonRepositoryImpl) GetPaginatedSeasons(ctx context.Context, sort string, order string, page int, pageSize int) ([]domain.Season, int64, error) {
	var seasons []model.Season
	var total int64

	// Count total records
	countQuery := sr.db.WithContext(ctx).Model(&model.Season{})
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("error counting total seasons: %w", err)
	}

	// Build the data query
	query := sr.db.WithContext(ctx).Model(&model.Season{})

	// Apply sorting (safe and validated)
	col, raw, err := BuildOrderClause(EntitySeason, sort, order)
	if err != nil {
		return nil, 0, fmt.Errorf("error building sort clause: %w", err)
	}

	if raw != "" {
		query = query.Order(raw)
	} else {
		query = query.Order(col)
	}

	// Apply pagination
	offset := page * pageSize
	query = query.Offset(offset).Limit(pageSize)

	// Execute the query
	if err := query.Find(&seasons).Error; err != nil {
		return nil, 0, fmt.Errorf("error fetching seasons: %w", err)
	}

	// Convert models to domain entities
	domainSeasons := sr.mapper.ModelListToDomain(seasons)
	return domainSeasons, total, nil
}

func (sr *SeasonRepositoryImpl) UpdateSeason(ctx context.Context, id uint64, season *domain.Season) error {
	// Convert domain to model for persistence
	modelSeason := sr.mapper.DomainToModel(season)

	return sr.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// If this season is being set as current, clear current flag from other seasons
		if modelSeason.IsCurrent {
			if err := clearCurrentSeasons(tx); err != nil {
				return err
			}
		}
		return tx.Model(&model.Season{}).
			Where(whereID, id).
			Select("*").
			Updates(modelSeason).Error
	})
}

func (sr *SeasonRepositoryImpl) DeleteSeason(ctx context.Context, id uint64) error {
	return translateDeleteError(sr.db.WithContext(ctx).Delete(&model.Season{}, id).Error)
}

func (sr *SeasonRepositoryImpl) SetCurrentSeason(ctx context.Context, id uint64) error {
	return sr.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := clearCurrentSeasons(tx); err != nil {
			return err
		}

		result := tx.Model(&model.Season{}).
			Where(whereID, id).
			Update("is_current", true)
		if result.Error != nil {
			return fmt.Errorf("failed to set current season: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("season with id %d not found", id)
		}
		return nil
	})
}
