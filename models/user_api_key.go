package models

import (
	"time"

	"gorm.io/gorm"
)

type UserApiKey struct {
	Id            uint           `json:"id" gorm:"primaryKey"`
	UserId        uint           `json:"user_id"`
	User          User           `json:"user" gorm:"foreignKey:UserId"`
	ApplicationId uint           `json:"application_id"`
	Application   Application    `json:"application" gorm:"foreignKey:ApplicationId"`
	ApiKey        string         `json:"api_key" gorm:"unique;size:255"`
	ExpiresAt     time.Time      `json:"expires_at"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}
