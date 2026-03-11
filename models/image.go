package models

import "gorm.io/gorm"

type Image struct {
	gorm.Model
	Id          uint   `json:"id"`
	Name        string `json:"name"`
	Image       string `json:"image"`
	WarehouseID uint   `json:"warehouse_id"`
}
