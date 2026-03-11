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

type RoleController struct {
	RoleService services.RoleServiceInterface
}

func (rc *RoleController) AllRoles(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "roles")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	roles, err := rc.RoleService.GetRoles()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Roles retrieved successfully",
		Data:    roles,
	})
}

func (rc *RoleController) CreateRole(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "roles")
	if err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	var roleDto fiber.Map
	if err := c.BodyParser(&roleDto); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	list := roleDto["permissions"].([]interface{})
	permissions := make([]models.Permission, len(list))
	for i, permissionsId := range list {
		id, _ := strconv.Atoi(permissionsId.(string))
		permissions[i] = models.Permission{
			Id: uint(id),
		}
	}
	role := models.Role{
		Name:        roleDto["name"].(string),
		Permissions: permissions,
	}
	if _, err := rc.RoleService.PostRole(&role); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	// return c.JSON(&role)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Role created successfully",
		Data:    &role,
	})
}

func (rc *RoleController) GetRole(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "roles")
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
	role := models.Role{
		Id: uint(id),
	}
	if _, err := rc.RoleService.GetPermissionsRole(&role); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	// return c.JSON(role)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Role retrieved successfully",
		Data:    &role,
	})
}

func (rc *RoleController) UpdateRole(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "roles")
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
	var roleDto fiber.Map
	if err := c.BodyParser(&roleDto); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	list := roleDto["permissions"].([]interface{})
	permissions := make([]models.Permission, len(list))
	for i, permissionsId := range list {
		id, _ := strconv.Atoi(permissionsId.(string))
		permissions[i] = models.Permission{
			Id: uint(id),
		}
	}
	roleToDelete := models.Role{}
	if err := rc.RoleService.DeleteRolById(&roleToDelete, uint(id)); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	role := models.Role{
		Id:          uint(id),
		Name:        roleDto["name"].(string),
		Permissions: permissions,
	}
	if err := rc.RoleService.PutRole(&role); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	// return c.JSON(role)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Role updated successfully",
		Data:    &role,
	})
}

func (rc *RoleController) DeleteRole(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "roles")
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
	role := models.Role{
		Id: uint(id),
	}
	if err := rc.RoleService.DeleteRole(&role); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	return nil
}

func (rc *RoleController) RestoreRole(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	role := models.Role{
		Id: uint(id),
	}
	if err := rc.RoleService.RestoreRole(&role, uint(id)); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	return nil
}
