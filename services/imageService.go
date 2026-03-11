package services

import (
	"errors"
	"fmt"
	"mime/multipart"
	"os"
	"strings"
	"templates/database"
	"templates/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type ImageOptions struct {
	Page      int
	First     int
	Rows      int
	Limit     int
	SortField string
	SortOrder int
	Name      string
	CreatedAt string
	UpdatedAt string
	DeletedAt string
}
type ImageServiceInterface interface {
	// GetImages(page int, id uint) fiber.Map
	GetImages(options ImageOptions, id uint) fiber.Map
	GetByName(image *models.Image, name string) (*models.Image, error)
	GetImage(image *models.Image, filename string) (*models.Image, error)
	PostImage(image *models.Image) error
	GetByUser(page int, id uint) fiber.Map
	GetById(image *models.Image, id uint) (*models.Image, error)
	DeleteImage(image *models.Image) error
	PutImage(image *models.Image) error
	RemoveImage(fileImage string, path string) error
	SaveImage(path string, filename string, file *multipart.FileHeader, c *fiber.Ctx) error
	GetLikeName(image *[]models.Image, name string) error
	Take(db *gorm.DB, limit int, offset int, id uint) interface{}
	Count(db *gorm.DB) int64
	VerifyWarehouseById(warehouse *models.Warehouse, id uint) error
	VerifyWarehouseImageById(id uint) error
}

type ImageService struct{}

// func (i *ImageService) GetImages(page int, id uint) fiber.Map {
// 	// var image models.Image
// 	return models.Paginate(database.DB, i, page, id)
// }

func (i *ImageService) GetImages(options ImageOptions, id uint) fiber.Map {
	var total int64
	if options.Page < 1 {
		options.Page = 1
	}
	var images []models.Image
	fmt.Println(images)
	order := "ASC"
	if options.SortOrder == -1 {
		order = "DESC"
	}
	query := database.DB.Model(&models.Image{})
	if options.Name != "" {
		query = query.Where("name ILIKE ?", "%"+options.Name+"%")
	}
	if options.CreatedAt != "" {
		if strings.Contains(options.CreatedAt, "/") {
			arr := strings.Split(options.CreatedAt, "/")
			query = query.Where("created_at >= ?", arr[0]).Where("created_at <= ?", arr[1])
		} else {
			query = query.Where("created_at ILIKE ?", "%"+options.CreatedAt+"%")

		}
	}
	if options.UpdatedAt != "" {
		if strings.Contains(options.UpdatedAt, "/") {
			arr := strings.Split(options.UpdatedAt, "/")
			query = query.Where("updated_at >= ?", arr[0]).Where("updated_at <= ?", arr[1])
		} else {
			query = query.Where("updated_at ILIKE ?", "%"+options.UpdatedAt+"%")
		}
	}
	if options.DeletedAt != "" {
		if strings.Contains(options.DeletedAt, "/") {
			arr := strings.Split(options.DeletedAt, "/")
			query = query.Where("deleted_at >= ?", arr[0]).Where("deleted_at <= ?", arr[1])
		} else {
			query = query.Where("deleted_at ILIKE ?", "%"+options.DeletedAt+"%")
		}
	}
	query.Count(&total)
	switch options.SortField {
	case "name":
		options.SortField = "name"
	case "createdAt":
		options.SortField = "created_at"
	case "updatedAt":
		options.SortField = "updated_at"
	case "deletedAt":
		options.SortField = "deleted_at"
	}
	err := query.Order(fmt.Sprintf("%s %s", options.SortField, order)).Limit(options.Rows).Offset(options.First).Find(&images).Error
	if err != nil {
		return fiber.Map{
			"error": err,
		}
	}
	for i := range images {
		images[i].Image = os.Getenv("HOST_BACKEND") + "/assets/imgs/" + images[i].Image
	}
	return fiber.Map{
		"data":  images,
		"total": total,
		"page":  options.Page,
		"limit": options.Limit,
	}
}

func (i *ImageService) GetByName(image *models.Image, name string) (*models.Image, error) {
	var total int64
	err := database.DB.Where("UPPER(name) = UPPER(?)", name).Find(image).Count(&total).Error
	if total == 0 {
		return nil, err
	}
	return image, errors.New("reptido")
}

func (i *ImageService) GetImage(image *models.Image, filename string) (*models.Image, error) {
	err := database.DB.Where("image = ?", filename).First(image).Error
	if err != nil {
		return nil, err
	}
	return image, nil
}

func (i *ImageService) PostImage(image *models.Image) error {
	err := database.DB.Create(image).Error
	if err != nil {
		return err
	}
	return nil
}

func (i *ImageService) GetByUser(page int, id uint) fiber.Map {
	// var image models.Image
	return models.Paginate(database.DB, i, page, id)
}

func (i *ImageService) GetById(image *models.Image, id uint) (*models.Image, error) {
	err := database.DB.Where("id = ?", id).First(image).Error
	if err != nil {
		return nil, err
	}
	return image, nil
}

func (i *ImageService) DeleteImage(image *models.Image) error {
	err := database.DB.Delete(image).Error
	if err != nil {
		return err
	}
	return nil
}

func (i *ImageService) PutImage(image *models.Image) error {
	err := database.DB.Where("id = ?", image.Id).Updates(image).Error
	if err != nil {
		return err
	}
	return nil
}

func (i *ImageService) RemoveImage(fileImage string, path string) error {
	// image := path + "/" + fileImage
	// err := os.Remove(image)
	// if err != nil {
	// 	return err
	// }
	// return nil
	// oldPath := path + "/" + fileImage
	// newPath := path + "/" + fileImage
	// err := os.Rename(oldPath, newPath)
	// if err != nil {
	// 	return err
	// }
	return nil
}

func (i *ImageService) SaveImage(path string, filename string, file *multipart.FileHeader, c *fiber.Ctx) error {
	savePath := fmt.Sprintf(path, filename)
	if err := c.SaveFile(file, savePath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "could not save image",
		})
	}
	return nil
}

func (i *ImageService) GetLikeName(image *[]models.Image, name string) error {
	err := database.DB.Where("UPPER(name) LIKE ?", "%"+name+"%").Find(image).Error
	if err != nil {
		return err
	}
	return nil
}

func (i *ImageService) Take(db *gorm.DB, limit int, offset int, id uint) interface{} {
	var images []models.Image
	db.Offset(offset).Limit(limit).Find(&images)
	return images
}

func (i *ImageService) Count(db *gorm.DB) int64 {
	var total int64
	db.Model(&models.Image{}).Count(&total)
	return total
}

func (i *ImageService) VerifyWarehouseById(warehouse *models.Warehouse, id uint) error {
	err := database.DB.Where("id = ?", id).First(warehouse).Error
	if err != nil {
		return err
	}
	return nil
}

func (i *ImageService) VerifyWarehouseImageById(id uint) error {
	var image models.Image
	err := database.DB.Joins("INNER JOIN warehouses w ON w.id = images.warehouse_id").Where("images.id = ?", id).First(&image).Error
	if err != nil {
		return err
	}
	return nil

}
