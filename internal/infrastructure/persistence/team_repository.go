package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/EdwinRincon/browersfc-api/adapter/persistence"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
	"gorm.io/gorm"
)

// TeamRepositoryImpl implements domain.TeamRepository interface.
type TeamRepositoryImpl struct {
	db     *gorm.DB
	mapper *persistence.TeamPersistenceMapper
}

func NewTeamRepository(db *gorm.DB) domain.TeamRepository {
	return &TeamRepositoryImpl{
		db:     db,
		mapper: persistence.NewTeamPersistenceMapper(),
	}
}

func (tr *TeamRepositoryImpl) CreateTeam(ctx context.Context, team *domain.Team) error {
	modelTeam := tr.mapper.DomainToModel(team)
	if err := tr.save(ctx, modelTeam); err != nil {
		return fmt.Errorf("failed to create team: %w", err)
	}

	// Update domain entity with generated ID and timestamps
	*team = *tr.mapper.ModelToDomain(modelTeam)
	return nil
}

func (tr *TeamRepositoryImpl) GetTeamByID(ctx context.Context, id uint64) (*domain.Team, error) {
	var team model.Team
	result := tr.db.WithContext(ctx).First(&team, id)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, fmt.Errorf("error getting team by ID: %w", result.Error)
	}

	return tr.mapper.ModelToDomain(&team), nil
}

func (tr *TeamRepositoryImpl) GetTeamByName(ctx context.Context, fullName string) (*domain.Team, error) {
	var team model.Team
	result := tr.db.WithContext(ctx).
		Where("short_name = ?", fullName).
		First(&team)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, fmt.Errorf("error getting team by name: %w", result.Error)
	}

	return tr.mapper.ModelToDomain(&team), nil
}

// GetClub retrieves the team of the club that owns the website.
func (tr *TeamRepositoryImpl) GetClub(ctx context.Context) (*domain.Team, error) {
	var team model.Team
	result := tr.db.WithContext(ctx).Where("is_club").First(&team)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, fmt.Errorf("error getting the club: %w", result.Error)
	}
	return tr.mapper.ModelToDomain(&team), nil
}

// GetPaginatedTeams retrieves a paginated list of teams with total count.
func (tr *TeamRepositoryImpl) GetPaginatedTeams(ctx context.Context, sort string, order string, page int, pageSize int) ([]domain.Team, int64, error) {
	teams, total, err := findPage[model.Team](tr.db.WithContext(ctx), EntityTeam, sort, order, page, pageSize)
	return tr.mapper.ModelListToDomain(teams), total, err
}

func (tr *TeamRepositoryImpl) UpdateTeam(ctx context.Context, team *domain.Team) error {
	modelTeam := tr.mapper.DomainToModel(team)
	if err := tr.save(ctx, modelTeam); err != nil {
		return fmt.Errorf("failed to update team: %w", err)
	}

	// Update domain entity with new timestamps
	*team = *tr.mapper.ModelToDomain(modelTeam)
	return nil
}

// save creates or updates a team. A new club takes the place of the previous one.
func (tr *TeamRepositoryImpl) save(ctx context.Context, team *model.Team) error {
	err := tr.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if team.IsClub {
			err := tx.Model(&model.Team{}).Where("is_club AND id <> ?", team.ID).Update("is_club", false).Error
			if err != nil {
				return err
			}
		}
		return tx.Save(team).Error
	})
	return translateWriteError(err)
}

func (tr *TeamRepositoryImpl) DeleteTeam(ctx context.Context, id uint64) error {
	result := tr.db.WithContext(ctx).Delete(&model.Team{}, id)
	if result.Error != nil {
		return translateDeleteError(result.Error)
	}
	return nil
}
