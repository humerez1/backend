package controllers

import (
	"strconv"
	"templates/controllers/response"
	"templates/models"
	"templates/services"

	"github.com/gofiber/fiber/v2"
)

type DimensionController struct {
	DimensionService services.DimensionServiceInterface
}

func (dc *DimensionController) AllDimension(c *fiber.Ctx) error {
	allDimension, err := dc.DimensionService.GetAllDimension()
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "success",
		Data:    allDimension,
	})
}

func (dc *DimensionController) GetDimension(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var dimension models.Dimension
	GetDimension, err := dc.DimensionService.GetDimensionById(&dimension, uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "success",
		Data:    GetDimension,
	})
}
