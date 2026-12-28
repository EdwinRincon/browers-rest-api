package persistence_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
)

func TestBroadcasts(t *testing.T) {
	db := newTestDB(t)
	createLeague(t, db)
	ctx := context.Background()
	matches := persistence.NewMatchRepository(db)
	if err := matches.CreateMatch(ctx, newMatch(time.Now())); err != nil {
		t.Fatal(err)
	}
	role := &model.Role{Name: domain.RoleTeam}
	if err := db.Create(role).Error; err != nil {
		t.Fatal(err)
	}
	user := &model.User{Name: "Ana", LastName: "Ruiz", Username: "ana@example.com", RoleID: role.ID}
	if err := db.Create(user).Error; err != nil {
		t.Fatal(err)
	}
	repo := persistence.NewBroadcastRepository(db)
	open := func() (uint64, error) {
		broadcast := &domain.Broadcast{
			MatchID: 1, UserID: user.ID, Name: "Banda", StartedAt: time.Now(),
			Connection: domain.VideoConnection{Session: "s", VideoTrack: "0", AudioTrack: "1"},
		}
		return broadcast.ID, repo.OpenBroadcast(ctx, broadcast)
	}

	// Many people open their cameras at the same time
	var all sync.WaitGroup
	var opened atomic.Int64
	for range 8 {
		all.Go(func() {
			if _, err := open(); err == nil {
				opened.Add(1)
			} else if !errors.Is(err, domain.ErrTooManyCameras) {
				t.Error(err)
			}
		})
	}
	all.Wait()
	cameras, err := repo.GetOpenBroadcasts(ctx, ptr(uint64(1)))
	if err != nil || opened.Load() != domain.MaxCameras || len(cameras) != domain.MaxCameras {
		t.Fatalf("%d opened, %d cameras, %v", opened.Load(), len(cameras), err)
	}
	if first := cameras[0]; first.UserID != user.ID || first.Connection.AudioTrack != "1" || first.MatchID != 1 {
		t.Errorf("camera = %+v", first)
	}

	id := cameras[0].ID
	if err := errors.Join(repo.AddWatchTime(ctx, id, 90*time.Second), repo.AddWatchTime(ctx, id, 10*time.Second), repo.EndBroadcast(ctx, id, time.Now())); err != nil {
		t.Fatal(err)
	}
	if ended, err := repo.GetBroadcast(ctx, id); err != nil || ended.EndedAt == nil {
		t.Errorf("ended = %+v, %v", ended, err)
	}
	if _, err := open(); err != nil {
		t.Errorf("a camera closed and there is no room for another: %v", err)
	}

	// What was watched still counts without the match and the account
	if err := errors.Join(matches.DeleteMatch(ctx, 1), db.Delete(user).Error); err != nil {
		t.Fatal(err)
	}
	if watched, err := repo.GetWatchTime(ctx, time.Now().Add(-time.Hour)); err != nil || watched != 100*time.Second {
		t.Errorf("watched = %s, %v", watched, err)
	}
	if watched, err := repo.GetWatchTime(ctx, time.Now().Add(time.Hour)); err != nil || watched != 0 {
		t.Errorf("watched next month = %s, %v", watched, err)
	}
	if orphans, err := repo.GetOpenBroadcasts(ctx, nil); err != nil || len(orphans) != domain.MaxCameras || orphans[0].MatchID != 0 || orphans[0].UserID != "" {
		t.Errorf("orphans = %+v, %v", orphans, err)
	}
}
