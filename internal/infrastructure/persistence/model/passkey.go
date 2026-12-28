package model

import "time"

// Passkey is a WebAuthn credential. Record holds the public key, never a secret.
type Passkey struct {
	ID           string     `gorm:"type:uuid;primaryKey"`
	UserID       string     `gorm:"type:uuid;not null;index"`
	CredentialID []byte     `gorm:"type:bytea;not null;uniqueIndex"`
	Name         string     `gorm:"type:varchar(50);not null"`
	Record       []byte     `gorm:"type:bytea;not null"`
	CreatedAt    time.Time  `gorm:"type:timestamptz;autoCreateTime"`
	LastUsedAt   *time.Time `gorm:"type:timestamptz"`
}

// Invitation is a pending invitation. The user ID is the key because each user has one at most.
type Invitation struct {
	UserID    string    `gorm:"type:uuid;primaryKey"`
	User      *User     `gorm:"constraint:OnDelete:CASCADE"`
	TokenHash string    `gorm:"type:char(64);not null;uniqueIndex"`
	ExpiresAt time.Time `gorm:"type:timestamptz;not null"`
	CreatedAt time.Time `gorm:"type:timestamptz;autoCreateTime"`
}

// AuthChallenge is a passkey operation in progress.
type AuthChallenge struct {
	ID        string    `gorm:"type:uuid;primaryKey"`
	Purpose   string    `gorm:"type:varchar(20);not null"`
	UserID    string    `gorm:"type:varchar(36);not null;index"`
	Session   []byte    `gorm:"type:bytea;not null"`
	ExpiresAt time.Time `gorm:"type:timestamptz;not null;index"`
}
