package models

import "gorm.io/gorm"

type Image struct {
	gorm.Model
	Id            uint        `json:"id"`
	Name          string      `json:"name"`
	Image         string      `json:"image"`
	Application   Application `json:"application" gorm:"foreignKey:ApplicationId;references:ID"`
	ApplicationId uint        `json:"application_id"`
}
