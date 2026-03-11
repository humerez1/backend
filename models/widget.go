package models

type Widget struct {
	Id        uint   `json:"id"`
	Name      string `json:"name"`
	Body      string `gorm:"type:text" json:"body"`
	Params    string `gorm:"type:json" json:"params"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
