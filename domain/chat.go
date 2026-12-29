package domain

import "time"

const (
	// MaxNickname and MaxChatText are the longest texts of the chat, in characters.
	MaxNickname = 20
	MaxChatText = 200
	// ChatHistory is how many messages somebody who arrives can read.
	ChatHistory = 100
)

// ChatMode is how much the visitors can write.
type ChatMode string

const (
	ChatOpen   ChatMode = "open"
	ChatSlow   ChatMode = "slow"   // One message at a time, with a long wait
	ChatClosed ChatMode = "closed" // Only for reading
)

// ChatMessage is a message of a visitor. It is never stored.
type ChatMessage struct {
	ID       uint64
	Author   string // The network of the visitor. It must never leave the API
	Nickname string
	Text     string
	SentAt   time.Time
}

// ChatChange is what the readers of a chat receive.
type ChatChange struct {
	Reset    bool // The messages replace the ones that the reader has
	Messages []ChatMessage
	Deleted  []uint64
	Mode     ChatMode
}

// ChatFeed delivers the changes of the chat of a match to its readers, in order.
type ChatFeed interface {
	Publish(matchID uint64, change ChatChange)
	// Follow returns a channel with the changes from now on. It closes when the chat ends, when
	// the server stops or when the reader is too slow. Call stop when the reader leaves.
	Follow(matchID uint64) (changes <-chan ChatChange, stop func())
	// End disconnects the readers of a match.
	End(matchID uint64)
}
