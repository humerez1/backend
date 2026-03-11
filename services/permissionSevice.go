package services

import (
	"templates/database"
	"templates/models"
)

type PermissionsServiceInterface interface {
	GetAllPermissions() ([]models.Permission, error)
}

type PermissionsService struct{}

func (p *PermissionsService) GetAllPermissions() ([]models.Permission, error) {
	var permissions []models.Permission
	err := database.DB.Find(&permissions).Error
	return permissions, err
}
