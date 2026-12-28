// Package live delivers the changes of the matches to the connected browsers.
package live

import (
	"sync"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// Hub implements domain.LiveFeed in memory, so it works with a single instance of the API.
type Hub struct {
	mu        sync.Mutex
	followers map[uint64]map[chan domain.LiveMatch]struct{}
	closed    bool
}

func NewHub() *Hub {
	return &Hub{followers: make(map[uint64]map[chan domain.LiveMatch]struct{})}
}

// Publish never waits for a follower: each one has room for one change, and a newer one
// replaces the one it has not read yet.
func (h *Hub) Publish(live domain.LiveMatch) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for changes := range h.followers[live.Match.ID] {
		select {
		case <-changes:
		default:
		}
		changes <- live
	}
}

func (h *Hub) Follow(matchID uint64) (<-chan domain.LiveMatch, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()

	changes := make(chan domain.LiveMatch, 1)
	if h.closed {
		close(changes)
		return changes, func() {}
	}
	if h.followers[matchID] == nil {
		h.followers[matchID] = make(map[chan domain.LiveMatch]struct{})
	}
	h.followers[matchID][changes] = struct{}{}

	return changes, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.followers[matchID], changes)
		if len(h.followers[matchID]) == 0 {
			delete(h.followers, matchID)
		}
	}
}

// Close ends every connection, which would otherwise delay the shutdown of the server.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for _, followers := range h.followers {
		for changes := range followers {
			close(changes)
		}
	}
	h.followers = nil
}
