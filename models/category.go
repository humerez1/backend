package models

type Category struct {
	Id         uint     `json:"id" gorm:"primaryKey"`
	Name       string   `json:"name"`
	Template   Template `json:"template" gorm:"foreignKey:TemplateID;references:ID"`
	TemplateID uint     `json:"template_id"`
}
