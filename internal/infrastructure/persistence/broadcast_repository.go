package persistence

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
)

const whereOpen = "ended_at IS NULL"

// BroadcastRepository implements domain.BroadcastRepository using GORM.
type BroadcastRepository struct {
	db *gorm.DB
}

func NewBroadcastRepository(db *gorm.DB) domain.BroadcastRepository {
	return &BroadcastRepository{db: db}
}

func (r *BroadcastRepository) OpenBroadcast(ctx context.Context, broadcast *domain.Broadcast) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Locking the match makes the cameras that open at the same time wait for each other
		var match model.Match
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Where(whereID, broadcast.MatchID).First(&match).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrRecordNotFound
		}
		if err != nil {
			return fmt.Errorf("lock the match: %w", err)
		}
		var open int64
		if err := tx.Model(&model.Broadcast{}).Where(whereMatchID, broadcast.MatchID).Where(whereOpen).Count(&open).Error; err != nil {
			return fmt.Errorf("count the cameras: %w", err)
		}
		if open >= domain.MaxCameras {
			return domain.ErrTooManyCameras
		}

		row := &model.Broadcast{
			MatchID: &broadcast.MatchID, UserID: &broadcast.UserID, Name: broadcast.Name, StartedAt: broadcast.StartedAt,
			Session: broadcast.Connection.Session, VideoTrack: broadcast.Connection.VideoTrack, AudioTrack: broadcast.Connection.AudioTrack,
		}
		if err := tx.Create(row).Error; err != nil {
			return translateWriteError(err)
		}
		broadcast.ID = row.ID
		return nil
	})
}

func (r *BroadcastRepository) GetBroadcast(ctx context.Context, id uint64) (*domain.Broadcast, error) {
	var row model.Broadcast
	err := r.db.WithContext(ctx).Where(whereID, id).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get a broadcast: %w", err)
	}
	broadcast := broadcastToDomain(&row)
	return &broadcast, nil
}

func (r *BroadcastRepository) GetOpenBroadcasts(ctx context.Context, matchID *uint64) ([]domain.Broadcast, error) {
	var rows []model.Broadcast
	query := whereOptional(r.db.WithContext(ctx).Where(whereOpen), "match_id", matchID)
	if err := query.Order("id").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("get the open broadcasts: %w", err)
	}
	broadcasts := make([]domain.Broadcast, len(rows))
	for i := range rows {
		broadcasts[i] = broadcastToDomain(&rows[i])
	}
	return broadcasts, nil
}

func (r *BroadcastRepository) EndBroadcast(ctx context.Context, id uint64, endedAt time.Time) error {
	return r.db.WithContext(ctx).Model(&model.Broadcast{}).Where(whereID, id).Where(whereOpen).Update("ended_at", endedAt).Error
}

func (r *BroadcastRepository) AddWatchTime(ctx context.Context, id uint64, watched time.Duration) error {
	return r.db.WithContext(ctx).Model(&model.Broadcast{}).Where(whereID, id).
		Update("watched_seconds", gorm.Expr("watched_seconds + ?", int64(watched/time.Second))).Error
}

func (r *BroadcastRepository) GetWatchTime(ctx context.Context, since time.Time) (time.Duration, error) {
	var seconds int64
	err := r.db.WithContext(ctx).Model(&model.Broadcast{}).Where("started_at >= ?", since).
		Select("COALESCE(SUM(watched_seconds), 0)").Scan(&seconds).Error
	if err != nil {
		return 0, fmt.Errorf("add up the time watched: %w", err)
	}
	return time.Duration(seconds) * time.Second, nil
}

func broadcastToDomain(row *model.Broadcast) domain.Broadcast {
	broadcast := domain.Broadcast{
		ID: row.ID, Name: row.Name, StartedAt: row.StartedAt, EndedAt: row.EndedAt,
		Connection: domain.VideoConnection{Session: row.Session, VideoTrack: row.VideoTrack, AudioTrack: row.AudioTrack},
	}
	if row.MatchID != nil {
		broadcast.MatchID = *row.MatchID
	}
	if row.UserID != nil {
		broadcast.UserID = *row.UserID
	}
	return broadcast
}
