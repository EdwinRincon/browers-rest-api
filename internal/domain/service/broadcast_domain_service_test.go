package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// onAir is a match store whose match has the given status, and starts now.
type onAir struct {
	domain.MatchRepository
	status string
}

func (m *onAir) GetMatchByID(_ context.Context, id uint64) (*domain.Match, error) {
	if id != 1 {
		return nil, nil
	}
	return &domain.Match{ID: 1, Status: m.status, Kickoff: time.Now(), HomeTeam: &domain.Team{ID: 1, IsClub: true}}, nil
}

type broadcastStore struct {
	rows    []domain.Broadcast
	watched time.Duration
}

func (s *broadcastStore) OpenBroadcast(_ context.Context, b *domain.Broadcast) error {
	b.ID = uint64(len(s.rows) + 1)
	s.rows = append(s.rows, *b)
	return nil
}

func (s *broadcastStore) GetBroadcast(_ context.Context, id uint64) (*domain.Broadcast, error) {
	if id == 0 || id > uint64(len(s.rows)) {
		return nil, nil
	}
	row := s.rows[id-1]
	return &row, nil
}

func (s *broadcastStore) GetOpenBroadcasts(context.Context, *uint64) ([]domain.Broadcast, error) {
	var open []domain.Broadcast
	for _, row := range s.rows {
		if row.EndedAt == nil {
			open = append(open, row)
		}
	}
	return open, nil
}

func (s *broadcastStore) EndBroadcast(_ context.Context, id uint64, at time.Time) error {
	s.rows[id-1].EndedAt = &at
	return nil
}

func (s *broadcastStore) AddWatchTime(_ context.Context, _ uint64, watched time.Duration) error {
	s.watched += watched
	return nil
}

func (s *broadcastStore) GetWatchTime(context.Context, time.Time) (time.Duration, error) {
	return s.watched, nil
}

// videoStore is a video server where every session has its own name.
type videoStore struct {
	sessions int
	closed   map[string]bool
	silent   bool
	broken   error
}

func (v *videoStore) connect() (domain.VideoConnection, string, error) {
	v.sessions++
	return domain.VideoConnection{Session: fmt.Sprint(v.sessions), VideoTrack: "0"}, "sdp", v.broken
}

func (v *videoStore) Publish(context.Context, string, string, string) (domain.VideoConnection, string, error) {
	return v.connect()
}

func (v *videoStore) Watch(context.Context, domain.VideoConnection) (domain.VideoConnection, string, error) {
	return v.connect()
}

func (v *videoStore) Answer(context.Context, domain.VideoConnection, string) error { return nil }

func (v *videoStore) Close(_ context.Context, c domain.VideoConnection) error {
	if v.broken == nil {
		v.closed[c.Session] = true
	}
	return v.broken
}

func (v *videoStore) IsReceiving(context.Context, domain.VideoConnection) (bool, error) {
	return !v.silent, v.broken
}

type cameraTest struct {
	*BroadcastDomainService
	match *onAir
	store *broadcastStore
	video *videoStore
}

func newCameraTest() *cameraTest {
	match, store, video := &onAir{status: "in_progress"}, &broadcastStore{}, &videoStore{closed: map[string]bool{}}
	return &cameraTest{NewBroadcastDomainService(match, store, video, noFollowers{}), match, store, video}
}

func (c *cameraTest) open(t *testing.T, user string) uint64 {
	t.Helper()
	broadcast := &domain.Broadcast{MatchID: 1, UserID: user, Name: " Banda "}
	if _, err := c.Open(context.Background(), broadcast, "offer", "0", ""); err != nil {
		t.Fatalf("open: %v", err)
	}
	return broadcast.ID
}

func wantError(t *testing.T, name string, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Errorf("%s: %v, want %v", name, got, want)
	}
}

func TestCamerasPerMatchAndPerPerson(t *testing.T) {
	c, ctx := newCameraTest(), context.Background()
	first := c.open(t, "ana")
	c.open(t, "luis")
	c.open(t, "eva")
	_, err := c.Open(ctx, &domain.Broadcast{MatchID: 1, UserID: "leo", Name: "Gol"}, "offer", "0", "")
	wantError(t, "fourth camera", err, domain.ErrTooManyCameras)

	c.open(t, "ana") // Her page was reloaded
	if c.store.rows[0].EndedAt == nil || !c.video.closed["1"] || c.store.rows[0].Name != "Banda" {
		t.Errorf("the previous camera of the same person is still open: %+v", c.store.rows[0])
	}
	wantError(t, "close a closed camera", c.Close(ctx, first, "ana", false), domain.ErrRecordNotFound)
	wantError(t, "close the camera of another", c.Close(ctx, 2, "ana", false), domain.ErrNotOwner)
	wantError(t, "an administrator closes any", c.Close(ctx, 2, "admin", true), nil)
}

func TestCamerasNeedAMatchOnAir(t *testing.T) {
	c, ctx := newCameraTest(), context.Background()
	for status, want := range map[string]error{"completed": domain.ErrMatchNotOnAir, "cancelled": domain.ErrMatchNotOnAir, "scheduled": nil} {
		c.match.status = status
		_, err := c.Open(ctx, &domain.Broadcast{MatchID: 1, UserID: "ana", Name: "Banda"}, "offer", "0", "")
		wantError(t, status, err, want)
	}
	_, err := c.Open(ctx, &domain.Broadcast{MatchID: 1, UserID: "ana", Name: "\u202e "}, "offer", "0", "")
	wantError(t, "name without characters", err, domain.ErrInvalidData)

	disabled := NewBroadcastDomainService(c.match, c.store, nil, noFollowers{})
	_, err = disabled.Open(ctx, &domain.Broadcast{MatchID: 1, Name: "Banda"}, "offer", "0", "")
	wantError(t, "without a video server", err, domain.ErrCamerasDisabled)
	disabled.Sweep(ctx)
}

func TestCamerasCloseByThemselves(t *testing.T) {
	tests := map[string]struct {
		after  time.Duration
		change func(*cameraTest)
		closed bool
	}{
		"in play":            {domain.MaxBroadcast - time.Second, func(*cameraTest) {}, false},
		"time limit":         {domain.MaxBroadcast, func(*cameraTest) {}, true},
		"match finished":     {time.Second, func(c *cameraTest) { c.match.status = "completed" }, true},
		"still connecting":   {10 * time.Second, func(c *cameraTest) { c.video.silent = true }, false},
		"no signal":          {time.Minute, func(c *cameraTest) { c.video.silent = true }, true},
		"video server fails": {domain.MaxBroadcast, func(c *cameraTest) { c.video.broken = errors.New("down") }, false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				c := newCameraTest()
				c.open(t, "ana")
				time.Sleep(tt.after)
				tt.change(c)
				c.Sweep(context.Background())
				if got := c.store.rows[0].EndedAt != nil; got != tt.closed || c.video.closed["1"] != tt.closed {
					t.Errorf("closed = %v, want %v", got, tt.closed)
				}
			})
		})
	}
}

func TestViewersHaveLimitedPlaces(t *testing.T) {
	c, ctx := newCameraTest(), context.Background()
	camera := c.open(t, "ana")
	var last string
	for i := range domain.MaxViewers {
		id, _, err := c.Watch(ctx, camera, fmt.Sprint(i/maxClientViewers))
		if err != nil {
			t.Fatalf("viewer %d: %v", i, err)
		}
		last = id
	}
	_, _, err := c.Watch(ctx, camera, "new")
	wantError(t, "no places", err, domain.ErrTooManyViewers)
	c.Leave(ctx, last)
	_, _, err = c.Watch(ctx, camera, "0")
	wantError(t, "a client with too many places", err, domain.ErrTooManyViewers)
	_, _, err = c.Watch(ctx, camera, "new")
	wantError(t, "a free place", err, nil)

	c.store.watched = domain.MaxMonthlyWatchTime
	c.Leave(ctx, last)
	_, _, err = c.Watch(ctx, camera, "other")
	wantError(t, "the month is used up", err, domain.ErrVideoQuota)
}

func TestViewersWhoDisappearLoseTheirPlace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, ctx := newCameraTest(), context.Background()
		camera := c.open(t, "ana")
		stays, _, _ := c.Watch(ctx, camera, "1") // Session 2
		gone, _, _ := c.Watch(ctx, camera, "2")  // Session 3
		wantError(t, "answer", c.Answer(ctx, stays, "sdp"), nil)
		for range 4 {
			time.Sleep(20 * time.Second)
			wantError(t, "stay", c.Stay(stays), nil)
			c.Sweep(ctx)
		}
		wantError(t, "stay after disappearing", c.Stay(gone), domain.ErrRecordNotFound)
		if c.video.closed["2"] || !c.video.closed["3"] {
			t.Errorf("closed = %v, want only the one who disappeared", c.video.closed)
		}
		// 80 seconds of the first, and 60 of the second until it was noticed
		if c.store.watched != 140*time.Second {
			t.Errorf("watched = %s", c.store.watched)
		}
		wantError(t, "close", c.Close(ctx, camera, "ana", false), nil)
		wantError(t, "stay without a camera", c.Stay(stays), domain.ErrRecordNotFound)
	})
}
