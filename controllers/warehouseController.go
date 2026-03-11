package controllers

import (
	"fmt"
	"strconv"
	"templates/controllers/response"
	"templates/middlewares"
	"templates/models"
	"templates/services"

	"github.com/gofiber/fiber/v2"
)

type WarehouseController struct {
	WarehouseService services.WarehouseServiceInterface
}

func (wc *WarehouseController) AllWarehouses(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "warehouses")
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
	Limit, _ := strconv.Atoi(c.Query("limit", "15"))
	search := c.Query("search", "")
	name := c.Query("name", "")
	sortBy := c.Query("sortBy", "created_at")
	sortOrder := c.Query("sortOrder", "desc")
	queryOptions := services.WarehousesOptions{
		Page:      page,
		Limit:     Limit,
		Search:    search,
		Name:      name,
		SortBy:    sortBy,
		SortOrder: sortOrder,
	}
	warehouses := wc.WarehouseService.GetWarehouses(queryOptions, userId)
	// return c.JSON(warehouses)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Warehouse retrieved successfully",
		Data:    warehouses,
	})
}

func (wc *WarehouseController) CreateWarehouse(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "warehouses")
	if err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	var warehouse models.Warehouse
	if err := c.BodyParser(&warehouse); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	createWarehouse, err := wc.WarehouseService.PostWarehouse(&warehouse)
	if err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	// return c.JSON(createWarehouse)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Warehouse created successfully",
		Data:    createWarehouse,
	})
}

func (wc *WarehouseController) UpdateWarehouse(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "warehouses")
	if err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	id, _ := strconv.Atoi(c.Params("id"))
	var warehouse models.Warehouse
	if err := c.BodyParser(&warehouse); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	if _, err := wc.WarehouseService.PutWarehouse(&warehouse, uint(id)); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	// return c.JSON(warehouse)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Warehouse updated successfully",
		Data:    warehouse,
	})
}

func (wc *WarehouseController) DeleteWarehouse(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "warehouses")
	if err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	id, _ := strconv.Atoi(c.Params("id"))
	var warehouse models.Warehouse
	if _, err := wc.WarehouseService.DeleteWarehouse(&warehouse, uint(id)); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	return nil
}

func (wc *WarehouseController) RestoreWarehouse(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "warehouses")
	if err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	id, _ := strconv.Atoi(c.Params("id"))
	var warehouse models.Warehouse
	if err := wc.WarehouseService.RestoreWarehouse(&warehouse, uint(id)); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	return nil
}
