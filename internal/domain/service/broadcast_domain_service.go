package service

import (
	"context"
	"crypto/rand"
	"log/slog"
	"sync"
	"time"

	"github.com/EdwinRincon/browersfc-api/domain"
)

const (
	// maxClientViewers stops one client from taking every place, and leaves room for the people
	// behind the same mobile network.
	maxClientViewers = 25
	// viewerTimeout is how long a viewer keeps the place without saying that they are still there.
	viewerTimeout = 50 * time.Second
	// connectionTime is what a phone may need until its video arrives.
	connectionTime = 45 * time.Second
	// closeTimeout limits the work that must finish even if the client has gone.
	closeTimeout = 5 * time.Second
)

// viewer is somebody who is watching a camera.
type viewer struct {
	broadcastID uint64
	client      string
	connection  domain.VideoConnection
	seenAt      time.Time
	countedAt   time.Time // The time watched until here is already counted
}

// BroadcastDomainService opens the cameras of the matches and enforces their limits. The viewers
// are in memory, so it works with a single instance of the API.
type BroadcastDomainService struct {
	matches    domain.MatchRepository
	broadcasts domain.BroadcastRepository
	video      domain.VideoServer // nil without cameras
	publisher  matchPublisher

	mu      sync.Mutex
	viewers map[string]*viewer
	watched map[uint64]time.Duration // Not saved yet, by broadcast
}

func NewBroadcastDomainService(matches domain.MatchRepository, broadcasts domain.BroadcastRepository, video domain.VideoServer, publisher matchPublisher) *BroadcastDomainService {
	return &BroadcastDomainService{
		matches: matches, broadcasts: broadcasts, video: video, publisher: publisher,
		viewers: make(map[string]*viewer), watched: make(map[uint64]time.Duration),
	}
}

// Open starts to send the video of a phone, and returns the answer that it needs to connect. The
// broadcast has the match, the user and the name. If the user had another camera in the match,
// it closes: a phone that lost its page must be able to start again.
func (s *BroadcastDomainService) Open(ctx context.Context, broadcast *domain.Broadcast, offer, videoTrack, audioTrack string) (string, error) {
	if s.video == nil {
		return "", domain.ErrCamerasDisabled
	}
	name, valid := domain.CleanText(broadcast.Name, domain.MaxCameraName)
	if !valid {
		return "", domain.ErrInvalidData
	}
	match, err := s.matches.GetMatchByID(ctx, broadcast.MatchID)
	switch {
	case err != nil:
		return "", err
	case match == nil:
		return "", domain.ErrRecordNotFound
	case match.ClubID() == 0:
		return "", domain.ErrNotClubMatch
	case !match.IsOnAir(time.Now()):
		return "", domain.ErrMatchNotOnAir
	}
	if err := s.closePrevious(ctx, broadcast.MatchID, broadcast.UserID); err != nil {
		return "", err
	}

	connection, answer, err := s.video.Publish(ctx, offer, videoTrack, audioTrack)
	if err != nil {
		return "", err
	}
	broadcast.Name, broadcast.Connection, broadcast.StartedAt = name, connection, time.Now()
	if err := s.broadcasts.OpenBroadcast(ctx, broadcast); err != nil {
		s.disconnect(ctx, connection)
		return "", err
	}
	s.publisher.Publish(ctx, broadcast.MatchID)
	return answer, nil
}

// closePrevious also checks that there is room, before connecting to the video server.
func (s *BroadcastDomainService) closePrevious(ctx context.Context, matchID uint64, userID string) error {
	open, err := s.broadcasts.GetOpenBroadcasts(ctx, &matchID)
	if err != nil {
		return err
	}
	others := 0
	for i := range open {
		if open[i].UserID != userID {
			others++
		} else if err := s.end(ctx, &open[i]); err != nil {
			return err
		}
	}
	if others >= domain.MaxCameras {
		return domain.ErrTooManyCameras
	}
	return nil
}

// Close ends a camera. Administrators can close any of them, and the rest only their own.
func (s *BroadcastDomainService) Close(ctx context.Context, id uint64, userID string, isAdmin bool) error {
	broadcast, err := s.openBroadcast(ctx, id)
	if err != nil {
		return err
	}
	if !isAdmin && broadcast.UserID != userID {
		return domain.ErrNotOwner
	}
	if err := s.end(ctx, broadcast); err != nil {
		return err
	}
	s.publisher.Publish(ctx, broadcast.MatchID)
	return nil
}

func (s *BroadcastDomainService) openBroadcast(ctx context.Context, id uint64) (*domain.Broadcast, error) {
	if s.video == nil {
		return nil, domain.ErrCamerasDisabled
	}
	broadcast, err := s.broadcasts.GetBroadcast(ctx, id)
	if err != nil {
		return nil, err
	}
	if broadcast == nil || broadcast.EndedAt != nil {
		return nil, domain.ErrRecordNotFound
	}
	return broadcast, nil
}

// end stops the video first: if that fails the camera stays open, and Sweep tries again.
func (s *BroadcastDomainService) end(ctx context.Context, broadcast *domain.Broadcast) error {
	if err := s.video.Close(ctx, broadcast.Connection); err != nil {
		return err
	}
	now := time.Now()
	s.mu.Lock()
	for id, viewer := range s.viewers {
		if viewer.broadcastID == broadcast.ID {
			s.count(viewer, now)
			delete(s.viewers, id)
		}
	}
	s.mu.Unlock()

	return s.broadcasts.EndBroadcast(ctx, broadcast.ID, now)
}

// Watch gives a place to a viewer of a camera. It returns the secret ID of the viewer and the
// offer that their browser has to answer.
func (s *BroadcastDomainService) Watch(ctx context.Context, broadcastID uint64, client string) (id, offer string, err error) {
	broadcast, err := s.openBroadcast(ctx, broadcastID)
	if err != nil {
		return "", "", err
	}
	if err := s.checkMonth(ctx); err != nil {
		return "", "", err
	}
	id, err = s.reserve(broadcastID, client)
	if err != nil {
		return "", "", err
	}
	connection, offer, err := s.video.Watch(ctx, broadcast.Connection)
	if err != nil {
		s.release(id)
		return "", "", err
	}

	s.mu.Lock()
	viewer, stays := s.viewers[id]
	if stays {
		viewer.connection = connection
	}
	s.mu.Unlock()
	if !stays { // The camera closed in the meantime
		s.disconnect(ctx, connection)
		return "", "", domain.ErrRecordNotFound
	}
	return id, offer, nil
}

func (s *BroadcastDomainService) checkMonth(ctx context.Context) error {
	now := time.Now().UTC()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	watched, err := s.broadcasts.GetWatchTime(ctx, month)
	if err != nil {
		return err
	}
	if watched >= domain.MaxMonthlyWatchTime {
		slog.Warn("The video of the month is used up", "event", "video_quota_reached")
		return domain.ErrVideoQuota
	}
	return nil
}

func (s *BroadcastDomainService) reserve(broadcastID uint64, client string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sameClient := 0
	for _, viewer := range s.viewers {
		if viewer.client == client {
			sameClient++
		}
	}
	if len(s.viewers) >= domain.MaxViewers || sameClient >= maxClientViewers {
		return "", domain.ErrTooManyViewers
	}
	id, now := rand.Text(), time.Now()
	s.viewers[id] = &viewer{broadcastID: broadcastID, client: client, seenAt: now, countedAt: now}
	return id, nil
}

// Answer completes the connection of a viewer.
func (s *BroadcastDomainService) Answer(ctx context.Context, viewerID, answer string) error {
	s.mu.Lock()
	viewer, found := s.viewers[viewerID]
	var connection domain.VideoConnection
	if found {
		connection = viewer.connection
	}
	s.mu.Unlock()
	if !found || connection.Session == "" {
		return domain.ErrRecordNotFound
	}
	return s.video.Answer(ctx, connection, answer)
}

// Stay keeps the place of a viewer. The error tells them that they no longer have one.
func (s *BroadcastDomainService) Stay(viewerID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	viewer, found := s.viewers[viewerID]
	if !found {
		return domain.ErrRecordNotFound
	}
	viewer.seenAt = time.Now()
	return nil
}

// Leave stops the video of a viewer, if they are still there.
func (s *BroadcastDomainService) Leave(ctx context.Context, viewerID string) {
	if viewer := s.release(viewerID); viewer != nil {
		s.disconnect(ctx, viewer.connection)
	}
}

func (s *BroadcastDomainService) release(viewerID string) *viewer {
	s.mu.Lock()
	defer s.mu.Unlock()
	viewer, found := s.viewers[viewerID]
	if !found {
		return nil
	}
	s.count(viewer, time.Now())
	delete(s.viewers, viewerID)
	return viewer
}

// count adds the time watched since the last count. The caller holds the lock.
func (s *BroadcastDomainService) count(viewer *viewer, now time.Time) {
	s.watched[viewer.broadcastID] += now.Sub(viewer.countedAt)
	viewer.countedAt = now
}

// disconnect stops a connection that nobody uses. A failure is only logged: without a browser at
// the other side, the video server stops by itself.
func (s *BroadcastDomainService) disconnect(ctx context.Context, connection domain.VideoConnection) {
	if connection.Session == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), closeTimeout)
	defer cancel()
	if err := s.video.Close(ctx, connection); err != nil {
		slog.Warn("Failed to close a video connection", "error", err)
	}
}

// Sweep enforces the limits that depend on time. The server calls it every few seconds, so the
// cameras close even if the phone does not cooperate.
func (s *BroadcastDomainService) Sweep(ctx context.Context) {
	if s.video == nil {
		return
	}
	for _, viewer := range s.expireViewers() {
		s.disconnect(ctx, viewer.connection)
	}
	broadcasts, err := s.broadcasts.GetOpenBroadcasts(ctx, nil)
	if err != nil {
		slog.Error("Failed to read the open cameras", "error", err)
	}
	for i := range broadcasts {
		s.check(ctx, &broadcasts[i])
	}
	s.saveWatchTime(ctx)
}

func (s *BroadcastDomainService) expireViewers() []*viewer {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	var expired []*viewer
	for id, viewer := range s.viewers {
		s.count(viewer, now)
		if now.Sub(viewer.seenAt) > viewerTimeout {
			expired = append(expired, viewer)
			delete(s.viewers, id)
		}
	}
	return expired
}

// check ends a camera that must not go on.
func (s *BroadcastDomainService) check(ctx context.Context, broadcast *domain.Broadcast) {
	ctx, cancel := context.WithTimeout(ctx, closeTimeout)
	defer cancel()

	reason, err := s.reasonToEnd(ctx, broadcast)
	if err == nil && reason != "" {
		err = s.end(ctx, broadcast)
	}
	if err != nil {
		slog.Error("Failed to check a camera", "broadcast_id", broadcast.ID, "error", err)
		return
	}
	if reason != "" {
		slog.Info("Camera closed", "event", "camera_closed", "broadcast_id", broadcast.ID, "reason", reason)
		if broadcast.MatchID != 0 {
			s.publisher.Publish(ctx, broadcast.MatchID)
		}
	}
}

func (s *BroadcastDomainService) reasonToEnd(ctx context.Context, broadcast *domain.Broadcast) (string, error) {
	age := time.Since(broadcast.StartedAt)
	if age >= domain.MaxBroadcast {
		return "time limit", nil
	}
	match, err := s.matches.GetMatchByID(ctx, broadcast.MatchID)
	if err != nil {
		return "", err
	}
	if match == nil || match.Status == "completed" || match.Status == "cancelled" {
		return "match finished", nil
	}
	if age < connectionTime {
		return "", nil
	}
	receiving, err := s.video.IsReceiving(ctx, broadcast.Connection)
	if err != nil || receiving {
		return "", err
	}
	return "no signal", nil
}

// saveWatchTime stores the whole seconds and keeps the rest for the next time.
func (s *BroadcastDomainService) saveWatchTime(ctx context.Context) {
	s.mu.Lock()
	pending := s.watched
	s.watched = make(map[uint64]time.Duration)
	s.mu.Unlock()

	for id, watched := range pending {
		whole := watched.Truncate(time.Second)
		if whole > 0 {
			if err := s.broadcasts.AddWatchTime(ctx, id, whole); err != nil {
				slog.Error("Failed to save the time watched", "broadcast_id", id, "error", err)
				whole = 0
			}
		}
		if rest := watched - whole; rest > 0 {
			s.mu.Lock()
			s.watched[id] += rest
			s.mu.Unlock()
		}
	}
}
