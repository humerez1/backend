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

type ApplicationController struct {
	ApplicationService services.ApplicationServiceInterface
}

func (ac *ApplicationController) AllApplications(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "applications")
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
	limit, _ := strconv.Atoi(c.Query("limit", "15"))
	search := c.Query("search", "")
	name := c.Query("name", "")
	sortBy := c.Query("sortBy", "created_at")
	sortOrder := c.Query("sortOrder", "desc")
	queryOptions := services.ApplicationsOptions{
		Page:      page,
		Limit:     limit,
		Search:    search,
		Name:      name,
		SortBy:    sortBy,
		SortOrder: sortOrder,
	}

	applications := ac.ApplicationService.GetApplications(queryOptions, userId)
	// return c.JSON(applications)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Applications retrieved successfully",
		Data:    applications,
	})
}

func (ac *ApplicationController) CreateApplication(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "applications")
	if err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	var applicationDto fiber.Map
	if err := c.BodyParser(&applicationDto); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	application := models.Application{
		Name: applicationDto["name"].(string),
	}
	if _, err := ac.ApplicationService.PostApplication(&application); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	// return c.JSON(&application)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Application created successfully",
		Data:    &application,
	})
}

func (ac *ApplicationController) UpdateApplication(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "applications")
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
	var application models.Application
	if err := c.BodyParser(&application); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	if _, err := ac.ApplicationService.PutApplication(&application, uint(id)); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	// return c.JSON(&application)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Application updated successfully",
		Data:    &application,
	})
}

func (ac *ApplicationController) DeleteApplication(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "applications")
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
	var application models.Application
	if _, err := ac.ApplicationService.DeleteApplication(&application, uint(id)); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	return nil
}

func (ac *ApplicationController) RestoreApplication(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "applications")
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
	var application models.Application
	if err := ac.ApplicationService.RestoreApplication(&application, uint(id)); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	return nil
}
