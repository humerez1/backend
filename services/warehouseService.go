package services

import (
	"errors"
	"fmt"
	"templates/database"
	"templates/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type WarehousesOptions struct {
	Page      int
	Limit     int
	Search    string
	Name      string
	SortBy    string
	SortOrder string
}

type WarehouseServiceInterface interface {
	PostWarehouse(warehouse *models.Warehouse) (*models.Warehouse, error)
	GetWarehouses(options WarehousesOptions, id uint) fiber.Map
	Take(db *gorm.DB, limit int, offset int, id uint) interface{}
	Count(db *gorm.DB) int64
	PutWarehouse(warehouse *models.Warehouse, id uint) (*models.Warehouse, error)
	DeleteWarehouse(warehouse *models.Warehouse, id uint) (*models.Warehouse, error)
	RestoreWarehouse(warehouse *models.Warehouse, id uint) error
}

type WarehouseService struct{}

func (w *WarehouseService) GetWarehouses(options WarehousesOptions, id uint) fiber.Map {
	// return models.Paginate(database.DB, w, page, id)
	if options.Page < 1 {
		options.Page = 1
	}
	offset := (options.Page - 1) * options.Limit
	var warehouses []models.Warehouse
	var total int64
	query := database.DB.Model(&models.Warehouse{})
	if options.Name != "" {
		query = query.Where("name ILIKE ?", "%"+options.Name+"%")
	}
	if options.Search != "" {
		query = query.Where("name ILIKE ?", "%"+options.Search+"%")
	}
	query.Count(&total)
	err := query.Order(fmt.Sprintf("%s %s", options.SortBy, options.SortOrder)).
		Limit(options.Limit).Offset(offset).Find(&warehouses).Error
	if err != nil {
		return fiber.Map{
			"error": err,
		}
	}
	return fiber.Map{
		"data":  warehouses,
		"total": total,
		"page":  options.Page,
		"limit": options.Limit,
	}
}

func (w *WarehouseService) PostWarehouse(warehouse *models.Warehouse) (*models.Warehouse, error) {
	if err := database.DB.Create(warehouse).Error; err != nil {
		return nil, err
	}
	return warehouse, nil
}

func (w *WarehouseService) Take(db *gorm.DB, limit int, offset int, id uint) interface{} {
	var warehouses []models.Warehouse
	db.Offset(offset).Limit(limit).Find(&warehouses)
	return warehouses
}

func (w *WarehouseService) Count(db *gorm.DB) int64 {
	var total int64
	db.Model(&models.Warehouse{}).Count(&total)
	return total
}

func (w *WarehouseService) PutWarehouse(warehouse *models.Warehouse, id uint) (*models.Warehouse, error) {
	err := w.findWarehouse(warehouse, id)
	if err != nil {
		return nil, err
	}
	err = database.DB.Where("id = ?", id).Updates(warehouse).Error
	if err != nil {
		return nil, err
	}
	return warehouse, nil
}

func (w *WarehouseService) DeleteWarehouse(warehouse *models.Warehouse, id uint) (*models.Warehouse, error) {
	err := w.findWarehouse(warehouse, id)
	if err != nil {
		return nil, err
	}
	err = database.DB.Where("id = ?", id).Delete(&warehouse).Error
	if err != nil {
		return nil, err
	}
	return warehouse, nil
}

func (w *WarehouseService) RestoreWarehouse(warehouse *models.Warehouse, id uint) error {
	err := w.findWarehouseWithDelete(warehouse, id)
	if err != nil {
		return err
	}
	err = database.DB.Model(warehouse).Unscoped().Where("id = ?", id).Update("deleted_at", nil).Error
	if err != nil {
		return err
	}
	return nil
}
func (w *WarehouseService) findWarehouse(warehouse *models.Warehouse, id uint) error {
	err := database.DB.Model(warehouse).Where("id = ?", id).First(warehouse).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("warehouse not found")
		}
		return err
	}
	return nil
}
func (w *WarehouseService) findWarehouseWithDelete(warehouse *models.Warehouse, id uint) error {
	err := database.DB.Unscoped().Model(warehouse).Where("id = ?", id).First(warehouse).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("warehouse not found")
		}
		return err
	}
	return nil
}
