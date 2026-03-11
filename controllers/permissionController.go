package controllers

import (
	"templates/controllers/response"
	"templates/services"

	"github.com/gofiber/fiber/v2"
)

type PermissionsController struct {
	Service services.PermissionsServiceInterface
}

func (p *PermissionsController) AllPermissions(c *fiber.Ctx) error {
	permissions, err := p.Service.GetAllPermissions()
	if err != nil {
		// return c.Status(500).JSON(fiber.Map{"error": "Error retrieving permissions"})
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Error retrieving permissions",
			Data:    nil,
		})
	}
	// return c.JSON(permissions)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Permissions retrieved successfully",
		Data:    permissions,
	})
}
