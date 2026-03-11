package services

import "github.com/gofiber/fiber/v2"

type AuthMiddlewareInterface interface {
	IsAuthenticated(c *fiber.Ctx) error
}

type ApplyAuthMiddlewareStruct struct {
	AuthMiddleware AuthMiddlewareInterface
}

func (aam *ApplyAuthMiddlewareStruct) IsAuthenticated(c *fiber.Ctx) error {
	return aam.AuthMiddleware.IsAuthenticated(c)
}
