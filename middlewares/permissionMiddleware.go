package middlewares

import (
	"errors"
	"strconv"
	"templates/database"
	"templates/models"
	"templates/util"

	"github.com/gofiber/fiber/v2"
)

type IsAuthorizedInterface interface {
	IsAuthorized(c *fiber.Ctx, page string) (uint, error)
}

type IsAuthorizedStruct struct{}

// func (ia *IsAuthorizedStruct) IsAuthorized(c *fiber.Ctx, page string) error {
// 	cookie := c.Cookies("jwt")
// 	ApplyJWT := util.ApplyJWTStruct{
// 		JWT: &util.JWTStruct{},
// 	}
// 	IdStr, err := ApplyJWT.JWT.ParseJwt(cookie)
// 	if err != nil {
// 		return err
// 	}
// 	Id, _ := strconv.Atoi(IdStr)
// 	var user = models.User{}
// 	database.DB.Preload("Role").Find(&user, Id)
// 	role := models.Role{
// 		Id: user.RoleId,
// 	}
// 	database.DB.Preload("Permissions").Find(&role)
// 	if c.Method() == "GET" {
// 		for _, permission := range role.Permissions {
// 			if permission.Name == "view_"+page || permission.Name == "edit_"+page || permission.Name == "create_"+page || permission.Name == "delete_"+page {
// 				return nil
// 			}
// 		}
// 	} else {
// 		for _, permission := range role.Permissions {
// 			if permission.Name == "edit_"+page || permission.Name == "create_"+page || permission.Name == "delete_"+page {
// 				return nil
// 			}
// 		}
// 	}

// 	c.Status(fiber.StatusUnauthorized)
// 	return errors.New("unauthorized")
// }

func (ia *IsAuthorizedStruct) IsAuthorized(c *fiber.Ctx, page string) (uint, error) {
	cookie := c.Cookies("jwt")
	ApplyJWT := util.ApplyJWTStruct{
		JWT: &util.JWTStruct{},
	}
	IdStr, err := ApplyJWT.JWT.ParseJwt(cookie)
	if err != nil {
		return 0, err
	}
	Id, _ := strconv.Atoi(IdStr)
	var user = models.User{}
	database.DB.Preload("Role").Find(&user, Id)
	role := models.Role{
		Id: user.RoleId,
	}
	database.DB.Preload("Permissions").Find(&role)
	if c.Method() == "GET" {
		for _, permission := range role.Permissions {
			if permission.Name == "view_"+page || permission.Name == "edit_"+page || permission.Name == "create_"+page || permission.Name == "delete_"+page {
				return uint(Id), nil
			}
		}
	} else {
		for _, permission := range role.Permissions {
			if permission.Name == "edit_"+page || permission.Name == "create_"+page || permission.Name == "delete_"+page {
				return uint(Id), nil
			}
		}
	}

	c.Status(fiber.StatusUnauthorized)
	return 0, errors.New("unauthorized")
}

type ApplyIsAuthorizedStruct struct {
	IsAuthorize IsAuthorizedInterface
}

func (aia *ApplyIsAuthorizedStruct) IsAuthorized(c *fiber.Ctx, page string) (uint, error) {
	if c.Locals("AuthorizationVerified") != nil {
		return 1, nil // Devuelve una respuesta simulada
	}
	return aia.IsAuthorize.IsAuthorized(c, page)
}
