package middlewares

import (
	"templates/controllers/response"
	"templates/util"

	"github.com/gofiber/fiber/v2"
)

type AuthMiddlewareStruct struct{}

func (am *AuthMiddlewareStruct) IsAuthenticated(c *fiber.Ctx) error {
	ApplyJWT := util.ApplyJWTStruct{
		JWT: &util.JWTStruct{},
	}
	cookie := c.Cookies("jwt")
	if _, err := ApplyJWT.JWT.ParseJwt(cookie); err != nil {
		c.Status(fiber.StatusUnauthorized)
		return c.Status(fiber.StatusUnauthorized).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Unauthenticated",
			Data:    nil,
		})
	}
	return c.Next()
}
