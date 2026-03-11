package controllers

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"templates/controllers/response"
	"templates/middlewares"
	"templates/models"
	"templates/services"

	"github.com/gofiber/fiber/v2"
)

type ImageController struct {
	ImageService services.ImageServiceInterface
}

func (ic *ImageController) AllImages(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "images")
	if err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	page, _ := strconv.Atoi(c.Query("page", "1"))

	first, _ := strconv.Atoi(c.Query("first"))
	rows, _ := strconv.Atoi(c.Query("rows"))
	sortField := c.Query("sortField")
	sortOrder, _ := strconv.Atoi(c.Query("sortOrder"))
	name := c.Query("name", "")
	createdAt := c.Query("createdAt")
	updatedAt := c.Query("updatedAt")
	deletedAt := c.Query("deletedAt")
	queryOptions := services.ImageOptions{
		Page:      page,
		First:     first,
		Rows:      rows,
		Limit:     rows,
		SortField: sortField,
		SortOrder: sortOrder,
		Name:      name,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
		DeletedAt: deletedAt,
	}

	// images := ic.ImageService.GetImages(page, userId)
	images := ic.ImageService.GetImages(queryOptions, userId)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Images retrieved successfully",
		Data:    images,
	})
}

func (ic *ImageController) Upload(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "images")
	if err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	name := c.FormValue("name")
	if name == "" {
		// return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
		// 	"error": "the name field is required",
		// })
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "the name field is required",
			Data:    nil,
		})
	}
	var existingImage models.Image
	if _, err := ic.ImageService.GetByName(&existingImage, name); err != nil {
		// return c.Status(fiber.StatusConflict).JSON(fiber.Map{
		// 	"error": "an image with this `name` already exists",
		// })
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "an image with this `name` already exists",
			Data:    nil,
		})
	}
	file, err := c.FormFile("image")
	if err != nil {
		// return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
		// 	"error": "the image field is required",
		// })
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "the image field is required",
			Data:    nil,
		})
	}
	filename := filepath.Base(file.Filename)
	if _, err := ic.ImageService.GetImage(&existingImage, filename); err == nil {
		// return c.Status(fiber.StatusConflict).JSON(fiber.Map{
		// 	"error": "an image with this `filename` already exists",
		// })
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "an image with this `filename` already exists",
			Data:    nil,
		})
	}
	if err := ic.ImageService.SaveImage("assets/imgs/%s", filename, file, c); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	warehouseIdStr := c.FormValue("warehouse_id")
	warehouseId, _ := strconv.Atoi(warehouseIdStr)
	image := models.Image{
		Name:        name,
		Image:       filename,
		WarehouseID: uint(warehouseId),
	}
	warehouse := models.Warehouse{}
	if err := ic.ImageService.VerifyWarehouseById(&warehouse, uint(warehouseId)); err != nil {
		// return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		// 	"error": "the warehouse does not exist",
		// })
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "the warehouse does not exist",
			Data:    nil,
		})
	}
	if err := ic.ImageService.PostImage(&image); err != nil {
		// return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		// 	"error": "could not save image data to the database",
		// })
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "could not save image data to the database",
			Data:    nil,
		})
	}
	// return c.JSON(fiber.Map{
	// 	"message": "image uploaded successfully",
	// 	"image":   image,
	// })
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "image uploaded successfully",
		Data:    image,
	})
}

func (ic *ImageController) GetImage(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "images")
	if err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	name := strings.ToUpper(c.Query("name"))
	var image []models.Image
	if err := ic.ImageService.GetLikeName(&image, name); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	// return c.JSON(image)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Image retrieved successfully",
		Data:    image,
	})
}

func (ic *ImageController) DeleteImage(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "images")
	if err != nil {
		return err
	}
	fmt.Println(userId)
	id, _ := strconv.Atoi(c.Params("id"))
	if err := ic.ImageService.VerifyWarehouseImageById(uint(id)); err != nil {
		// return c.Status(fiber.StatusConflict).JSON(fiber.Map{
		// 	"error": "the warehouse does not exist",
		// })
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "the warehouse does not exist",
			Data:    nil,
		})
	}
	image := models.Image{}
	img, err := ic.ImageService.GetById(&image, uint(id))
	if err != nil {
		// return c.Status(fiber.StatusConflict).JSON(fiber.Map{
		// 	"error": "an image with this filename already exists",
		// })
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "an image with this filename already exists",
			Data:    nil,
		})
	}
	if err := ic.ImageService.RemoveImage(img.Image, "assets/imgs"); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	if err := ic.ImageService.DeleteImage(&image); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	return nil
}

func (ic *ImageController) UpdateImage(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "images")
	if err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	name := c.FormValue("name")
	if name == "" {
		// return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
		// 	"error": "the `name` field is required",
		// })
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "the `name` field is required",
			Data:    nil,
		})
	}
	var existingImage models.Image
	if _, err := ic.ImageService.GetByName(&existingImage, name); err != nil {
		// return c.Status(fiber.StatusConflict).JSON(fiber.Map{
		// 	"error": "an image with this `name` already exists",
		// })
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "an image with this `name` already exists",
			Data:    nil,
		})
	}
	file, err := c.FormFile("image")
	if err != nil {
		// return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
		// 	"error": "the image field is required",
		// })
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "the image field is required",
			Data:    nil,
		})
	}
	filename := filepath.Base(file.Filename)
	if _, err := ic.ImageService.GetImage(&existingImage, filename); err == nil {
		// return c.Status(fiber.StatusConflict).JSON(fiber.Map{
		// 	"error": "an image with this `filename` already exists",
		// })
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "an image with this `filename` already exists",
			Data:    nil,
		})
	}
	id, _ := strconv.Atoi(c.Params("id"))
	if err := ic.ImageService.VerifyWarehouseImageById(uint(id)); err != nil {
		// return c.Status(fiber.StatusConflict).JSON(fiber.Map{
		// 	"error": "the warehouse does not exist",
		// })
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "the warehouse does not exist",
			Data:    nil,
		})
	}
	image := models.Image{
		Id:    uint(id),
		Image: filename,
	}
	img, err := ic.ImageService.GetById(&image, uint(id))
	if err != nil {
		// return c.Status(fiber.StatusConflict).JSON(fiber.Map{
		// 	"error": "an image with this filename already exists",
		// })
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "an image with this filename already exists",
			Data:    nil,
		})
	}
	if err := ic.ImageService.RemoveImage(img.Image, "assets/imgs"); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	if err := c.BodyParser(&image); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	if err := ic.ImageService.SaveImage("assets/imgs/%s", filename, file, c); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	imageData := models.Image{
		Id:    uint(id),
		Name:  name,
		Image: filename,
	}
	if err := ic.ImageService.PutImage(&imageData); err != nil {
		// return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		// 	"error": "could not update image",
		// })
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "could not update image",
			Data:    nil,
		})
	}
	// return c.JSON(fiber.Map{
	// 	"message": "image updated successfully",
	// 	"data":    imageData,
	// })
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "image updated successfully",
		Data:    imageData,
	})
}
