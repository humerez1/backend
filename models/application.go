package models

import "gorm.io/gorm"

type Application struct {
	gorm.Model
	Id         uint        `json:"id"`
	Name       string      `json:"name"`
	Warehouses []Warehouse `json:"warehouses" gorm:"foreignKey:ApplicationId"`
}
