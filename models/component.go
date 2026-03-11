package models

import "encoding/json"

type Component struct {
	ID           int64           `json:"id" db:"id"`
	TypeReport   string          `json:"type_report" db:"type_report"`
	Label        string          `json:"label" db:"label"`
	Category     string          `json:"category" db:"category"`
	Attributes   json.RawMessage `json:"attributes" db:"attributes"`
	Style        string          `json:"style" db:"style"`
	Type         string          `json:"type" db:"type"`
	TagName      string          `json:"tagName" db:"tagName"`
	Removable    bool            `json:"removable" db:"removable"`
	Draggable    string          `json:"draggable" db:"draggable"`
	Copyable     bool            `json:"copyable" db:"copyable"`
	Dropable     bool            `json:"dropable" db:"dropable"`
	Content      string          `json:"content" db:"content"`
	Columns      string          `json:"columns" db:"columns"`
	Placeholders string          `json:"placeholders" db:"placeholders"`
	Data         json.RawMessage `json:"data" db:"data"` // Aquí los datos pueden tener cualquier tipo
}
