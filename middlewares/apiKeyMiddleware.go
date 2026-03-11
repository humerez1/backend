package middlewares

import (
	"templates/controllers/response"
	"templates/services"

	"github.com/gofiber/fiber/v2"
)

type ApiKeyMiddlewareInterface interface {
	RequireApiKey(c *fiber.Ctx) error
}

type ApiKeyMiddlewareStruct struct {
	ApiKeyService services.ApiKeyServiceInterface
}

func (am *ApiKeyMiddlewareStruct) RequireApiKey(c *fiber.Ctx) error {
	// Buscar la API key en diferentes lugares
	apiKey := c.Get("X-API-Key")
	if apiKey == "" {
		apiKey = c.Get("Authorization")
		if apiKey != "" {
			// Remover "Bearer " si está presente
			if len(apiKey) > 7 && apiKey[:7] == "Bearer " {
				apiKey = apiKey[7:]
			}
		}
	}
	if apiKey == "" {
		apiKey = c.Query("apikey")
	}

	if apiKey == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(response.ResponseHTTP{
			Success: false,
			Message: "API key is required",
			Data:    nil,
		})
	}

	// Validar la API key
	userApiKey, err := am.ApiKeyService.GetApiKeyByValue(apiKey)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Invalid API key",
			Data:    nil,
		})
	}

	// Verificar si la API key no ha expirado
	if !am.ApiKeyService.IsApiKeyValid(userApiKey) {
		return c.Status(fiber.StatusUnauthorized).JSON(response.ResponseHTTP{
			Success: false,
			Message: "API key has expired",
			Data:    nil,
		})
	}

	// Guardar información del usuario y aplicación en el contexto
	c.Locals("user_id", userApiKey.UserId)
	c.Locals("user", userApiKey.User)
	c.Locals("application_id", userApiKey.ApplicationId)
	c.Locals("application", userApiKey.Application)
	c.Locals("api_key", userApiKey)

	return c.Next()
}

type ApplyApiKeyMiddlewareStruct struct {
	ApiKeyMiddleware ApiKeyMiddlewareInterface
}

func (aam *ApplyApiKeyMiddlewareStruct) RequireApiKey(c *fiber.Ctx) error {
	return aam.ApiKeyMiddleware.RequireApiKey(c)
}
