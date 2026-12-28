package persistence

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/EdwinRincon/browersfc-api/adapter/persistence"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
)

const (
	whereMatchID  = "match_id = ?"
	whereInPlay   = "id = ? AND status = 'in_progress'"
	whereInLineup = "match_id = ? AND player_id = ?"
)

// LiveMatchRepository implements domain.LiveMatchRepository using GORM.
type LiveMatchRepository struct {
	db           *gorm.DB
	playerMapper *persistence.PlayerPersistenceMapper
}

func NewLiveMatchRepository(db *gorm.DB) domain.LiveMatchRepository {
	return &LiveMatchRepository{db: db, playerMapper: persistence.NewPlayerPersistenceMapper()}
}

func (r *LiveMatchRepository) StartMatch(ctx context.Context, matchID uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		pending := tx.Model(&model.Match{}).Where("id = ? AND status IN ('scheduled', 'postponed')", matchID)
		start := map[string]any{"status": "in_progress", "home_goals": 0, "away_goals": 0}
		if err := updateOne(pending, start, domain.ErrMatchNotPending); err != nil {
			return err
		}
		return tx.Where(whereMatchID, matchID).Delete(&model.Goal{}).Error
	})
}

func (r *LiveMatchRepository) FinishMatch(ctx context.Context, matchID uint64) error {
	inPlay := r.db.WithContext(ctx).Model(&model.Match{}).Where(whereInPlay, matchID)
	return updateOne(inPlay, map[string]any{"status": "completed"}, domain.ErrMatchNotInPlay)
}

func (r *LiveMatchRepository) AddGoal(ctx context.Context, goal *domain.Goal, lastGoalID uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		match, err := lockInPlay(tx, goal.MatchID)
		if err != nil {
			return err
		}
		last, err := lastGoal(tx, goal.MatchID)
		if err != nil {
			return err
		}
		if last.ID != lastGoalID {
			return domain.ErrScoreChanged
		}
		if err := changeScore(tx, match, goal.TeamID, 1); err != nil {
			return err
		}
		if goal.PlayerID != nil {
			lineup := tx.Model(&model.MatchPlayer{}).Where(whereInLineup, goal.MatchID, *goal.PlayerID)
			if err := updateOne(lineup, map[string]any{"goals": gorm.Expr("goals + 1")}, domain.ErrPlayerNotInMatch); err != nil {
				return err
			}
		}
		return translateWriteError(tx.Create(&model.Goal{
			MatchID: goal.MatchID, TeamID: goal.TeamID, PlayerID: goal.PlayerID, ScoredAt: goal.ScoredAt,
		}).Error)
	})
}

func (r *LiveMatchRepository) UndoGoal(ctx context.Context, matchID, goalID uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		match, err := lockInPlay(tx, matchID)
		if err != nil {
			return err
		}
		last, err := lastGoal(tx, matchID)
		if err != nil {
			return err
		}
		if last.ID == 0 || last.ID != goalID {
			return domain.ErrScoreChanged
		}

		if err := changeScore(tx, match, last.TeamID, -1); err != nil {
			return err
		}
		if last.PlayerID != nil {
			// The lineup may have changed since the goal
			err := tx.Model(&model.MatchPlayer{}).Where(whereInLineup, matchID, *last.PlayerID).
				Update("goals", gorm.Expr("GREATEST(goals - 1, 0)")).Error
			if err != nil {
				return fmt.Errorf("remove the goal from the player: %w", err)
			}
		}
		return tx.Delete(last).Error
	})
}

// GetGoals returns the goals of a match in the order they were scored
func (r *LiveMatchRepository) GetGoals(ctx context.Context, matchID uint64) ([]domain.Goal, error) {
	var rows []model.Goal
	err := r.db.WithContext(ctx).Preload("Player").Where(whereMatchID, matchID).Order("id").Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("get the goals of a match: %w", err)
	}
	goals := make([]domain.Goal, len(rows))
	for i, row := range rows {
		goals[i] = domain.Goal{
			ID: row.ID, MatchID: row.MatchID, TeamID: row.TeamID, PlayerID: row.PlayerID, ScoredAt: row.ScoredAt,
			Player: r.playerMapper.ModelToDomain(row.Player),
		}
	}
	return goals, nil
}

// lockInPlay makes the other changes of the match wait until the transaction ends.
func lockInPlay(tx *gorm.DB, matchID uint64) (*model.Match, error) {
	var match model.Match
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(whereInPlay, matchID).First(&match).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrMatchNotInPlay
	}
	if err != nil {
		return nil, fmt.Errorf("lock the match: %w", err)
	}
	return &match, nil
}

// lastGoal returns an empty goal when the match has none.
func lastGoal(tx *gorm.DB, matchID uint64) (*model.Goal, error) {
	var goal model.Goal
	if err := tx.Where(whereMatchID, matchID).Order("id DESC").Limit(1).Find(&goal).Error; err != nil {
		return nil, fmt.Errorf("find the last goal: %w", err)
	}
	return &goal, nil
}

func changeScore(tx *gorm.DB, match *model.Match, teamID uint64, change int) error {
	column := "away_goals"
	if teamID == match.HomeTeamID {
		column = "home_goals"
	}
	err := tx.Model(match).Update(column, gorm.Expr("GREATEST("+column+" + ?, 0)", change)).Error
	if err != nil {
		return fmt.Errorf("change the score: %w", err)
	}
	return nil
}

// updateOne returns the given error when no row passes the conditions of the query.
func updateOne(query *gorm.DB, values map[string]any, missing error) error {
	result := query.Updates(values)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return missing
	}
	return nil
}
