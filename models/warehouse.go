package models

import "gorm.io/gorm"

type Warehouse struct {
	gorm.Model
	Id            uint    `json:"id"`
	Name          string  `json:"name"`
	ApplicationId uint    `json:"application_id"`
	Images        []Image `json:"images" gorm:"foreignKey:WarehouseID"`
}
