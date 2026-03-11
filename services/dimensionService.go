package services

import (
	"templates/database"
	"templates/models"
)

type DimensionServiceInterface interface {
	GetAllDimension() ([]models.Dimension, error)
	GetDimensionById(dimension *models.Dimension, id uint) (*models.Dimension, error)
}

type DimensionService struct{}

func (d *DimensionService) GetAllDimension() ([]models.Dimension, error) {
	var dimensions []models.Dimension
	err := database.DB.Find(&dimensions).Error
	if err != nil {
		return nil, err
	}
	return dimensions, nil
}

func (d *DimensionService) GetDimensionById(dimension *models.Dimension, id uint) (*models.Dimension, error) {
	err := database.DB.Where("id = ?", id).First(&dimension).Error
	if err != nil {
		return nil, err
	}
	return dimension, nil
}
