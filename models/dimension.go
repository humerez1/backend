package models

import (
	"time"
)

type Dimension struct {
	Id        uint      `json:"id"`
	Name      string    `json:"name"`
	Dimension string    `json:"dimension"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedAt time.Time `json:"created_at"`
}
