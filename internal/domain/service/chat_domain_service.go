package service

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// messageLimit is how many messages are allowed in a time.
type messageLimit struct {
	messages int
	within   time.Duration
}

var (
	authorLimit = messageLimit{messages: 5, within: 10 * time.Second}
	slowLimit   = messageLimit{messages: 1, within: 30 * time.Second}
	// roomLimit bounds what the server sends when many people write at once.
	roomLimit = messageLimit{messages: 30, within: 10 * time.Second}
)

// reservedNames are parts of nicknames that would look like somebody of the club.
var reservedNames = []string{"admin", "moderador", "browers"}

// chatRoom is the chat of a match.
type chatRoom struct {
	mode     domain.ChatMode
	lastID   uint64
	messages []domain.ChatMessage   // The last ones
	sent     map[string][]time.Time // When each author wrote, for the limits
	allSent  []time.Time
	muted    map[string]bool
}

// ChatDomainService runs the chats of the matches. They are in memory, so they work with a single
// instance of the API and disappear when the match ends.
type ChatDomainService struct {
	matches domain.MatchRepository
	feed    domain.ChatFeed

	mu    sync.Mutex // Also keeps the changes of the feed in order
	rooms map[uint64]*chatRoom
}

func NewChatDomainService(matches domain.MatchRepository, feed domain.ChatFeed) *ChatDomainService {
	return &ChatDomainService{matches: matches, feed: feed, rooms: make(map[uint64]*chatRoom)}
}

// Follow returns the current messages of a chat and its changes from then on. See domain.ChatFeed.
func (s *ChatDomainService) Follow(ctx context.Context, matchID uint64) (domain.ChatChange, <-chan domain.ChatChange, func(), error) {
	if err := s.ensureRoom(ctx, matchID); err != nil {
		return domain.ChatChange{}, nil, nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	room, found := s.rooms[matchID]
	if !found { // It ended in the meantime
		return domain.ChatChange{}, nil, nil, domain.ErrMatchNotOnAir
	}
	changes, stop := s.feed.Follow(matchID)
	current := domain.ChatChange{Reset: true, Messages: append([]domain.ChatMessage(nil), room.messages...), Mode: room.mode}
	return current, changes, stop, nil
}

// Post sends a message to everybody. The author identifies who writes, for the limits.
func (s *ChatDomainService) Post(ctx context.Context, matchID uint64, author, nickname, text string) error {
	nickname, validName := domain.CleanText(nickname, domain.MaxNickname)
	text, validText := domain.CleanText(text, domain.MaxChatText)
	if !validName || !validText {
		return domain.ErrInvalidData
	}
	if isReserved(nickname) {
		return domain.ErrNicknameReserved
	}
	if err := s.ensureRoom(ctx, matchID); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	room, found := s.rooms[matchID]
	if !found {
		return domain.ErrMatchNotOnAir
	}
	now := time.Now()
	if err := room.admit(author, now); err != nil {
		return err
	}
	room.lastID++
	message := domain.ChatMessage{ID: room.lastID, Author: author, Nickname: nickname, Text: text, SentAt: now}
	room.messages = append(room.messages, message)
	if extra := len(room.messages) - domain.ChatHistory; extra > 0 {
		room.messages = append([]domain.ChatMessage(nil), room.messages[extra:]...)
	}
	s.feed.Publish(matchID, domain.ChatChange{Messages: []domain.ChatMessage{message}, Mode: room.mode})
	return nil
}

// admit applies the limits to a new message, and counts it.
func (r *chatRoom) admit(author string, now time.Time) error {
	if r.muted[author] {
		return domain.ErrChatMuted
	}
	limit := authorLimit
	switch r.mode {
	case domain.ChatClosed:
		return domain.ErrChatClosed
	case domain.ChatSlow:
		limit = slowLimit
	}
	if !limit.allows(r.sent[author], now) || !roomLimit.allows(r.allSent, now) {
		return domain.ErrChatTooFast
	}
	r.sent[author] = append(recent(r.sent[author], now), now)
	r.allSent = append(recent(r.allSent, now), now)
	return nil
}

func (l messageLimit) allows(sent []time.Time, now time.Time) bool {
	return len(sent) < l.messages || now.Sub(sent[len(sent)-l.messages]) >= l.within
}

// recent leaves out the times that no longer matter for any limit.
func recent(sent []time.Time, now time.Time) []time.Time {
	for len(sent) > 0 && now.Sub(sent[0]) >= slowLimit.within {
		sent = sent[1:]
	}
	return sent
}

// Delete removes a message for everybody.
func (s *ChatDomainService) Delete(matchID, messageID uint64) error {
	return s.moderate(matchID, messageID, func(_ *chatRoom, chosen, message domain.ChatMessage) bool {
		return message.ID == chosen.ID
	})
}

// Mute removes every message of the author of one, who cannot write again in the match. The
// author is a network, so it can also silence other people who share it.
func (s *ChatDomainService) Mute(matchID, messageID uint64) error {
	return s.moderate(matchID, messageID, func(room *chatRoom, chosen, message domain.ChatMessage) bool {
		room.muted[chosen.Author] = true
		return message.Author == chosen.Author
	})
}

// moderate deletes the messages that must go because of the chosen one.
func (s *ChatDomainService) moderate(matchID, messageID uint64, mustGo func(room *chatRoom, chosen, message domain.ChatMessage) bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	room, found := s.rooms[matchID]
	if !found {
		return domain.ErrRecordNotFound
	}
	var chosen *domain.ChatMessage
	for i := range room.messages {
		if room.messages[i].ID == messageID {
			chosen = &room.messages[i]
		}
	}
	if chosen == nil {
		return domain.ErrRecordNotFound
	}
	var kept []domain.ChatMessage
	var deleted []uint64
	for _, message := range room.messages {
		if mustGo(room, *chosen, message) {
			deleted = append(deleted, message.ID)
		} else {
			kept = append(kept, message)
		}
	}
	room.messages = kept
	s.feed.Publish(matchID, domain.ChatChange{Deleted: deleted, Mode: room.mode})
	return nil
}

// UnmuteAll lets everybody write again.
func (s *ChatDomainService) UnmuteAll(ctx context.Context, matchID uint64) error {
	return s.change(ctx, matchID, func(room *chatRoom) { clear(room.muted) })
}

// SetMode changes how much the visitors can write.
func (s *ChatDomainService) SetMode(ctx context.Context, matchID uint64, mode domain.ChatMode) error {
	if mode != domain.ChatOpen && mode != domain.ChatSlow && mode != domain.ChatClosed {
		return domain.ErrInvalidData
	}
	return s.change(ctx, matchID, func(room *chatRoom) {
		room.mode = mode
		s.feed.Publish(matchID, domain.ChatChange{Mode: mode})
	})
}

func (s *ChatDomainService) change(ctx context.Context, matchID uint64, change func(room *chatRoom)) error {
	if err := s.ensureRoom(ctx, matchID); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	room, found := s.rooms[matchID]
	if !found {
		return domain.ErrMatchNotOnAir
	}
	change(room)
	return nil
}

// ensureRoom opens the chat of a match on air, unless it is open. Sweep closes it.
func (s *ChatDomainService) ensureRoom(ctx context.Context, matchID uint64) error {
	s.mu.Lock()
	_, found := s.rooms[matchID]
	s.mu.Unlock()
	if found {
		return nil
	}
	match, err := s.matches.GetMatchByID(ctx, matchID)
	switch {
	case err != nil:
		return err
	case match == nil:
		return domain.ErrRecordNotFound
	case match.ClubID() == 0:
		return domain.ErrNotClubMatch
	case !match.IsOnAir(time.Now()):
		return domain.ErrMatchNotOnAir
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, found := s.rooms[matchID]; !found {
		s.rooms[matchID] = &chatRoom{mode: domain.ChatOpen, sent: make(map[string][]time.Time), muted: make(map[string]bool)}
	}
	return nil
}

// Sweep ends the chats of the matches that are over, and forgets who wrote long ago.
func (s *ChatDomainService) Sweep(ctx context.Context) {
	now := time.Now()
	var matchIDs []uint64
	s.mu.Lock()
	for matchID, room := range s.rooms {
		matchIDs = append(matchIDs, matchID)
		for author, sent := range room.sent {
			if len(recent(sent, now)) == 0 {
				delete(room.sent, author)
			}
		}
	}
	s.mu.Unlock()

	for _, matchID := range matchIDs {
		match, err := s.matches.GetMatchByID(ctx, matchID)
		if err != nil {
			slog.Error("Failed to check the match of a chat", "match_id", matchID, "error", err)
			continue
		}
		if match != nil && match.IsOnAir(now) {
			continue
		}
		s.mu.Lock()
		delete(s.rooms, matchID)
		s.feed.End(matchID)
		s.mu.Unlock()
	}
}

// isReserved ignores the case, the accents that do not matter here and what is not a letter.
func isReserved(nickname string) bool {
	letters := strings.Map(func(r rune) rune {
		if !unicode.IsLetter(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, nickname)
	for _, name := range reservedNames {
		if strings.Contains(letters, name) {
			return true
		}
	}
	return false
}
