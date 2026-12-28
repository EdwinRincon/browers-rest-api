package dto

import (
	"encoding/json"
	"time"
)

// CeremonyResponse starts a passkey operation. The options are the JSON form that the
// browser's PublicKeyCredential methods take.
type CeremonyResponse struct {
	ChallengeID string          `json:"challenge_id"`
	Options     json.RawMessage `json:"options" swaggertype:"object"`
}

// FinishLoginRequest carries the response of the browser to a login.
type FinishLoginRequest struct {
	ChallengeID string          `json:"challenge_id" binding:"required,uuid"`
	Credential  json.RawMessage `json:"credential" binding:"required" swaggertype:"object"`
}

// RegisterPasskeyRequest carries a new passkey.
type RegisterPasskeyRequest struct {
	ChallengeID string          `json:"challenge_id" binding:"required,uuid"`
	Credential  json.RawMessage `json:"credential" binding:"required" swaggertype:"object"`
	Name        string          `json:"name" binding:"required,max=50" example:"Móvil de Ana"`
}

// BeginInvitationRequest carries the secret of an invitation link.
type BeginInvitationRequest struct {
	Token string `json:"token" binding:"required,max=100"`
}

// FinishInvitationRequest carries the first passkey of an invited user.
type FinishInvitationRequest struct {
	BeginInvitationRequest
	RegisterPasskeyRequest
}

// InvitationResponse is a link that must reach only the invited person. It is shown once.
type InvitationResponse struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
}

// PasskeyResponse describes a passkey without its key.
type PasskeyResponse struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}
