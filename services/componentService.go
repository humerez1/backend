package services

import (
	"templates/database"
	"templates/models"
)

type ComponentServiceInterface interface {
	GetComponents() ([]models.Component, error)
}

type ComponentService struct{}

func (cs *ComponentService) GetComponents() ([]models.Component, error) {
	var components []models.Component
	if err := database.DB.Find(&components).Error; err != nil {
		return nil, err
	}
	return components, nil
}
