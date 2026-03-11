package services

import (
	"fmt"
	"templates/database"
	"templates/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type ApplicationsOptions struct {
	Page      int
	Limit     int
	Search    string
	Name      string
	SortBy    string
	SortOrder string
}

type ApplicationServiceInterface interface {
	GetApplications(queryOptions ApplicationsOptions, id uint) fiber.Map
	GetApplication(id uint) (*models.Application, error)
	GetNameApplication(nameapp string) (*models.Application, error)
	Take(db *gorm.DB, limit int, offset int, id uint) interface{}
	Count(db *gorm.DB) int64
	PostApplication(application *models.Application) (*models.Application, error)
	PutApplication(application *models.Application, id uint) (*models.Application, error)
	DeleteApplication(application *models.Application, id uint) (*models.Application, error)
	RestoreApplication(application *models.Application, id uint) error
}

type ApplicationService struct{}

func (a *ApplicationService) GetApplications(queryOptions ApplicationsOptions, id uint) fiber.Map {
	// return models.Paginate(database.DB, a, page, id)
	if queryOptions.Page < 1 {
		queryOptions.Page = 1
	}
	offset := (queryOptions.Page - 1) * queryOptions.Limit
	var applications []models.Application
	var total int64
	query := database.DB.Preload("Warehouses").Model(&models.Application{})
	if queryOptions.Name != "" {
		query = query.Where("name ILIKE ?", "%"+queryOptions.Name+"%")
	}
	if queryOptions.Search != "" {
		query = query.Where("name ILIKE ?", "%"+queryOptions.Search+"%")
	}
	query.Count(&total)
	err := query.Order(fmt.Sprintf("%s %s", queryOptions.SortBy, queryOptions.SortOrder)).
		Limit(queryOptions.Limit).Offset(offset).Find(&applications).Error
	if err != nil {
		return fiber.Map{
			"error": err,
		}
	}
	return fiber.Map{
		"data":  applications,
		"total": total,
		"page":  queryOptions.Page,
		"limit": queryOptions.Limit,
	}
}

func (a *ApplicationService) Take(db *gorm.DB, limit int, offset int, id uint) interface{} {
	var application []models.Application
	db.Offset(offset).Limit(limit).Preload("Warehouses").Find(&application)
	return application
}

func (a *ApplicationService) Count(db *gorm.DB) int64 {
	var total int64
	db.Model(&models.Application{}).Count(&total)
	return total
}

func (a *ApplicationService) PostApplication(application *models.Application) (*models.Application, error) {
	err := database.DB.Create(application).Error
	if err != nil {
		return nil, err
	}
	return application, nil
}

func (a *ApplicationService) GetApplication(id uint) (*models.Application, error) {
	var application models.Application
	result := database.DB.Where("id = ?", id).First(&application)
	if result.Error != nil {
		return nil, result.Error
	}
	return &application, nil
}

func (a *ApplicationService) GetNameApplication(nameapp string) (*models.Application, error) {
	var application models.Application
	result := database.DB.Where("name = ?", nameapp).First(&application)
	if result.Error != nil {
		return nil, result.Error
	}
	return &application, nil
}

func (a *ApplicationService) PutApplication(application *models.Application, id uint) (*models.Application, error) {
	err := database.DB.Where("id = ?", id).Updates(application).Error
	if err != nil {
		return nil, err
	}
	return application, nil
}

func (a *ApplicationService) DeleteApplication(application *models.Application, id uint) (*models.Application, error) {
	err := database.DB.Where("id = ?", id).Delete(&application).Error
	if err != nil {
		return nil, err
	}
	return application, nil
}

func (a *ApplicationService) RestoreApplication(application *models.Application, id uint) error {
	err := database.DB.Model(application).Unscoped().Where("id = ?", id).Update("deleted_at", nil).Error
	if err != nil {
		return err
	}
	return nil
}
