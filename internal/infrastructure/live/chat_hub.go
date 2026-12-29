package live

import (
	"sync"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// pendingChanges is how many changes wait for a slow reader. One who does not keep up is
// disconnected, and gets the current messages when the browser connects again.
const pendingChanges = 64

// ChatHub implements domain.ChatFeed in memory, so it works with a single instance of the API.
type ChatHub struct {
	mu      sync.Mutex
	readers map[uint64]map[chan domain.ChatChange]struct{}
	closed  bool
}

func NewChatHub() *ChatHub {
	return &ChatHub{readers: make(map[uint64]map[chan domain.ChatChange]struct{})}
}

// Publish never waits for a reader.
func (h *ChatHub) Publish(matchID uint64, change domain.ChatChange) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for changes := range h.readers[matchID] {
		select {
		case changes <- change:
		default:
			h.remove(matchID, changes)
		}
	}
}

func (h *ChatHub) Follow(matchID uint64) (<-chan domain.ChatChange, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()

	changes := make(chan domain.ChatChange, pendingChanges)
	if h.closed {
		close(changes)
		return changes, func() {}
	}
	if h.readers[matchID] == nil {
		h.readers[matchID] = make(map[chan domain.ChatChange]struct{})
	}
	h.readers[matchID][changes] = struct{}{}

	return changes, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.remove(matchID, changes)
	}
}

func (h *ChatHub) End(matchID uint64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for changes := range h.readers[matchID] {
		h.remove(matchID, changes)
	}
}

// Close ends every connection, which would otherwise delay the shutdown of the server.
func (h *ChatHub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for matchID, readers := range h.readers {
		for changes := range readers {
			h.remove(matchID, changes)
		}
	}
}

// remove closes the channel of a reader who is still there. The caller holds the lock.
func (h *ChatHub) remove(matchID uint64, changes chan domain.ChatChange) {
	if _, found := h.readers[matchID][changes]; !found {
		return
	}
	close(changes)
	delete(h.readers[matchID], changes)
	if len(h.readers[matchID]) == 0 {
		delete(h.readers, matchID)
	}
}
