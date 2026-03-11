package models

import "gorm.io/gorm"

type Permission struct {
	gorm.Model
	Id   uint   `json:"id"`
	Name string `json:"name"`
}
