package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	Id           uint           `json:"id"`
	FirstName    string         `json:"first_name"`
	LastName     string         `json:"last_name"`
	Email        string         `json:"email" gorm:"unique"`
	Password     string         `json:"-" gorm:"size:255"`
	RoleId       uint           `json:"role_id"`
	Role         Role           `json:"role" gorm:"foreignKey:RoleId"`
	Applications []Application  `json:"applications" gorm:"many2many:user_applications;"`
	Admins       []*User        `json:"admins,omitempty" gorm:"many2many:user_admins;foreignKey:Id;joinForeignKey:SubordinateID;References:Id;joinReferences:AdminID"`
	Subordinates []*User        `json:"subordinates,omitempty" gorm:"many2many:user_admins;foreignKey:Id;joinForeignKey:AdminID;References:Id;joinReferences:SubordinateID"`
	Status       string         `json:"status" gorm:"status"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}
