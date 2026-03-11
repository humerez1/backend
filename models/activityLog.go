package models

import (
	"time"

	"gorm.io/datatypes"
)

type ActivityLog struct {
	ID          uint           `gorm:"primaryKey"`
	UserID      uint           `gorm:""`
	Action      string         `gorm:"size:50;not null"`
	EntityType  string         `gorm:"size:50;not null"`
	EntityID    uint           `gorm:""`
	Timestamp   time.Time      `gorm:"autoCreateTime"`
	Properties  datatypes.JSON `gorm:"type:json"`
	Description string         `gorm:"size:255"`
	User        string         `gorm:"size:255"`
	Application string         `gorm:"size:255"`
	Warehouse   string         `gorm:"size:255"`
}
