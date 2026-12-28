package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID             string     `gorm:"type:uuid;primaryKey" json:"id"`
	Name           string     `gorm:"type:varchar(35);not null" json:"name" binding:"required,min=2,max=35"`
	LastName       string     `gorm:"type:varchar(35);not null" json:"last_name" binding:"required,min=2,max=35"`
	Username       string     `gorm:"type:varchar(50);not null;uniqueIndex" json:"username" binding:"required,safe_email"`
	Birthdate      *time.Time `gorm:"type:date" json:"birthdate" example:"1990-01-01"`
	ImgProfile     string     `gorm:"type:varchar(255)" json:"img_profile,omitempty" binding:"omitempty,url"`
	ImgBanner      string     `gorm:"type:varchar(255)" json:"img_banner,omitempty" binding:"omitempty,url"`
	RoleID         uint64     `gorm:"not null;index" json:"role_id" binding:"required,min=1"`
	Role           *Role      `gorm:"foreignKey:RoleID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"role,omitempty" binding:"-"`
	SessionVersion uint64     `gorm:"not null;default:0" json:"-"`
	Passkeys       []Passkey  `gorm:"constraint:OnDelete:CASCADE" json:"-" binding:"-"`
	CreatedAt      time.Time  `gorm:"type:timestamptz;not null;autoCreateTime" json:"created_at,omitempty"`
	UpdatedAt      time.Time  `gorm:"type:timestamptz;not null;autoUpdateTime" json:"updated_at,omitempty"`
}

// BeforeCreate will set a UUID rather than numeric ID.
func (u *User) BeforeCreate(tx *gorm.DB) error {

	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	return nil
}
