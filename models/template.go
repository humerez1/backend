package models

import (
	"encoding/json"
	"time"
)

/*type Template struct {
	Id        uint      `json:"id"`
	Name      string    `json:"name"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}*/

type Template struct {
	ID           int64           `json:"id" db:"id"`
	Name         string          `json:"name" db:"name"`
	TypeReport   string          `json:"type_report" db:"type_report"`
	Category     string          `json:"category" db:"category"`
	Style        string          `json:"style" db:"style"`
	Removable    bool            `json:"removable" db:"removable"`
	Draggable    string          `json:"draggable" db:"draggable"`
	Copyable     bool            `json:"copyable" db:"copyable"`
	Dropable     bool            `json:"dropable" db:"dropable"`
	Body         string          `json:"body" db:"body"`
	Content      string          `json:"content" db:"content"`
	Columns      string          `json:"columns" db:"columns"`
	Placeholders string          `json:"placeholders" db:"placeholders"`
	Data         json.RawMessage `json:"data" db:"data"` // Aquí los datos pueden tener cualquier tipo
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	Format       string          `json:"format" db:"format"`
	Grape        string          `json:"grape" db:"grape"`
	Api          string          `json:"api" db:"api"`
	// TagName      string          `json:"tagName" db:"tagName"`
	Application   Application `json:"application" gorm:"foreignKey:ApplicationId;references:ID"`
	ApplicationId uint        `json:"application_id"`
}
