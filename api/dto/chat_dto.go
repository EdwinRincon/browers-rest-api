package dto

import "time"

// The exact limits are in the domain. These ones only stop nonsense.

type PostMessageRequest struct {
	Nickname string `json:"nickname" binding:"required,max=100"`
	Text     string `json:"text" binding:"required,max=1000"`
}

type ChatModeRequest struct {
	Mode string `json:"mode" binding:"required" enums:"open,slow,closed"`
}

// ChatMessageResponse does not identify the author.
type ChatMessageResponse struct {
	ID       uint64    `json:"id"`
	Nickname string    `json:"nickname"`
	Text     string    `json:"text"`
	SentAt   time.Time `json:"sent_at"`
}

// ChatChangeResponse is an event of the chat.
type ChatChangeResponse struct {
	Reset    bool                  `json:"reset"` // The messages replace the ones that the reader has
	Messages []ChatMessageResponse `json:"messages"`
	Deleted  []uint64              `json:"deleted"` // IDs of the messages to remove
	Mode     string                `json:"mode" enums:"open,slow,closed"`
}
