package domain

import (
	"context"
	"time"
)

const (
	// MaxCameras is how many cameras a match can have at once.
	MaxCameras = 3
	// MaxViewers is how many people can watch the cameras at once.
	MaxViewers = 100
	// MaxBroadcast is the longest that a camera stays open.
	MaxBroadcast = 2 * time.Hour
	// MaxCameraName is the longest name of a camera, in characters.
	MaxCameraName = 30

	// Sending video costs money after the first 1000 GB of each month. The API only estimates
	// what it uses, so its limit leaves room: a full audience until the last camera closes.
	maxMonthlyVideo     = 800_000_000_000
	videoBytesPerSecond = 2_100_000 / 8 // Video at 2 Mbps and its sound
)

// MaxMonthlyWatchTime is how long all the viewers together can watch in a month.
const MaxMonthlyWatchTime = maxMonthlyVideo / videoBytesPerSecond * time.Second

// Broadcast is a camera of a match. The video is never stored.
type Broadcast struct {
	ID         uint64
	MatchID    uint64 // Zero if the match was deleted
	UserID     string // Empty if the account was deleted
	Name       string
	StartedAt  time.Time
	EndedAt    *time.Time
	Connection VideoConnection
}

// VideoConnection identifies the tracks of a phone or of a viewer in the video server.
type VideoConnection struct {
	Session    string
	VideoTrack string
	AudioTrack string // Empty without sound
}

// VideoServer receives the video of each camera and sends a copy to each viewer. The offers and
// answers are the WebRTC descriptions that both sides exchange to connect.
type VideoServer interface {
	// Publish connects a phone, whose offer has the given tracks. It returns ErrInvalidData if
	// the server rejects them.
	Publish(ctx context.Context, offer, videoTrack, audioTrack string) (connection VideoConnection, answer string, err error)
	// Watch prepares a viewer of a camera, who has to answer the offer.
	Watch(ctx context.Context, camera VideoConnection) (viewer VideoConnection, offer string, err error)
	Answer(ctx context.Context, viewer VideoConnection, answer string) error
	// Close stops the video of a phone or of a viewer. Closing it twice is not an error.
	Close(ctx context.Context, connection VideoConnection) error
	// IsReceiving reports whether the video of a phone still arrives.
	IsReceiving(ctx context.Context, camera VideoConnection) (bool, error)
}

// BroadcastRepository stores who used a camera, when, and how much it was watched.
type BroadcastRepository interface {
	// OpenBroadcast returns ErrTooManyCameras if the match already has MaxCameras.
	OpenBroadcast(ctx context.Context, broadcast *Broadcast) error
	GetBroadcast(ctx context.Context, id uint64) (*Broadcast, error)
	// GetOpenBroadcasts returns the open cameras of a match, or all of them without one, the
	// oldest first.
	GetOpenBroadcasts(ctx context.Context, matchID *uint64) ([]Broadcast, error)
	EndBroadcast(ctx context.Context, id uint64, endedAt time.Time) error
	// AddWatchTime adds whole seconds.
	AddWatchTime(ctx context.Context, id uint64, watched time.Duration) error
	// GetWatchTime returns the time watched in the broadcasts that started since a moment.
	GetWatchTime(ctx context.Context, since time.Time) (time.Duration, error)
}
