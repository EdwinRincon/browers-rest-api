package service

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// liveStore is a match in play: its goals are the ones that are added.
type liveStore struct {
	domain.LiveMatchRepository
	goals []domain.Goal
}

func (s *liveStore) StartMatch(context.Context, uint64) error  { return nil }
func (s *liveStore) FinishMatch(context.Context, uint64) error { return nil }
func (s *liveStore) AddGoal(_ context.Context, goal *domain.Goal, _ uint64) error {
	added := *goal
	if goal.PlayerID != nil {
		added.Player = &domain.Player{ID: *goal.PlayerID, NickName: "Nine"}
	}
	s.goals = append(s.goals, added)
	return nil
}
func (s *liveStore) UndoGoal(context.Context, uint64, uint64) error {
	s.goals = s.goals[:len(s.goals)-1]
	return nil
}
func (s *liveStore) GetGoals(context.Context, uint64) ([]domain.Goal, error) {
	return s.goals, nil
}

type feedStore struct {
	domain.LiveFeed
	published []domain.LiveMatch
}

func (f *feedStore) Publish(live domain.LiveMatch) { f.published = append(f.published, live) }

func TestLiveMatchTellsItsFollowers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := context.Background()
		feed, sender := &feedStore{}, newSentNotices()
		subscriptions := &subscriptionStore{saved: []domain.PushSubscription{browser("/a"), browser("/gone")}}
		live := NewLiveMatchDomainService(&matchStore{}, &liveStore{}, noCameras{}, feed, NewNotificationDomainService(subscriptions, sender))

		scorer := uint64(9)
		steps := []struct {
			do     func() error
			kind   domain.NoticeKind
			scorer string
			goals  int
		}{
			{func() error { return live.Start(ctx, 1) }, domain.NoticeStart, "", 0},
			{func() error { return live.AddGoal(ctx, 1, 1, &scorer, 0) }, domain.NoticeGoal, "Nine", 1},
			{func() error { return live.AddGoal(ctx, 1, 2, nil, 1) }, domain.NoticeGoal, "", 2},
			{func() error { return live.UndoGoal(ctx, 1, 2) }, domain.NoticeCorrection, "", 1},
			{func() error { return live.Finish(ctx, 1) }, domain.NoticeEnd, "", 1},
		}
		for i, step := range steps {
			if err := step.do(); err != nil {
				t.Fatalf("%s: %v", step.kind, err)
			}
			if len(feed.published) != i+1 || len(feed.published[i].Goals) != step.goals {
				t.Fatalf("%s: published %+v", step.kind, feed.published)
			}
			if notice := <-sender.notices; notice.Kind != step.kind || notice.Scorer != step.scorer {
				t.Errorf("notice = %+v, want %s by %q", notice, step.kind, step.scorer)
			}
			synctest.Wait()
		}
		if !slices.Contains(subscriptions.deleted, browser("/gone").Endpoint) {
			t.Error("a browser that cancelled is still subscribed")
		}
	})
}

func TestLiveMatchRules(t *testing.T) {
	ctx := context.Background()
	feed := &feedStore{}
	live := NewLiveMatchDomainService(&matchStore{}, &liveStore{}, noCameras{}, feed, NewNotificationDomainService(nil, nil))
	player := uint64(9)
	for name, tt := range map[string]struct {
		err, want error
	}{
		"missing match":           {live.Start(ctx, 2), domain.ErrRecordNotFound},
		"match between rivals":    {live.Start(ctx, 3), domain.ErrNotClubMatch},
		"goal of another team":    {live.AddGoal(ctx, 1, 7, nil, 0), domain.ErrInvalidData},
		"rival goal with scorer":  {live.AddGoal(ctx, 1, 2, &player, 0), domain.ErrInvalidData},
		"finish a missing match":  {live.Finish(ctx, 2), domain.ErrRecordNotFound},
		"undo in a missing match": {live.UndoGoal(ctx, 2, 1), domain.ErrRecordNotFound},
	} {
		if !errors.Is(tt.err, tt.want) {
			t.Errorf("%s: error = %v, want %v", name, tt.err, tt.want)
		}
	}
	if len(feed.published) != 0 {
		t.Errorf("published %d changes that did not happen", len(feed.published))
	}
}

type noCameras struct{ domain.BroadcastRepository }

func (noCameras) GetOpenBroadcasts(context.Context, *uint64) ([]domain.Broadcast, error) {
	return nil, nil
}
