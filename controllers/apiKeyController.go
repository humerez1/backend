package controllers

import (
	"templates/controllers/response"
	"templates/dto"
	"templates/services"

	"github.com/gofiber/fiber/v2"
)

type ApiKeyController struct {
	ApiKeyService services.ApiKeyServiceInterface
}

// GenerateApiKey genera una API key para un usuario y aplicación específicos
//
// @Summary Generar API key de usuario
// @Description Genera una API key para el email y aplicación proporcionados. Si no existen, los crea automáticamente
// @Tag ApiKey
// @Accept json
// @Produce json
// @Param input body dto.ApiKeyRequest true "Email del usuario y nombre de la aplicación"
// @Success 200 {object} response.ResponseHTTP
// @Failure 400 {object} response.ResponseHTTP
// @Failure 500 {object} response.ResponseHTTP
// @Router /api/v1/apikey/generate [post]
func (ac *ApiKeyController) GenerateApiKey(c *fiber.Ctx) error {
	var data dto.ApiKeyRequest
	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Invalid request format",
			Data:    nil,
		})
	}

	// Validar campos requeridos
	if data.Email == "" || data.App == "" {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Email and app are required fields",
			Data:    nil,
		})
	}

	// Generar la API key (crea usuario y aplicación si no existen)
	userApiKey, err := ac.ApiKeyService.GenerateApiKey(data.Email, data.App)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}

	// Preparar respuesta con la API key
	responseData := fiber.Map{
		"api_key":    userApiKey.ApiKey,
		"expires_at": userApiKey.ExpiresAt,
		"user": fiber.Map{
			"id":         userApiKey.User.Id,
			"email":      userApiKey.User.Email,
			"first_name": userApiKey.User.FirstName,
			"last_name":  userApiKey.User.LastName,
		},
		"application": fiber.Map{
			"id":   userApiKey.Application.Id,
			"name": userApiKey.Application.Name,
		},
	}

	return c.Status(fiber.StatusOK).JSON(response.ResponseHTTP{
		Success: true,
		Message: "API key generated successfully (user and/or application created if needed)",
		Data:    responseData,
	})
}

// ValidateApiKey valida si una API key es válida y no ha expirado
//
// @Summary Validar API key
// @Description Valida si una API key existe y no ha expirado
// @Tag ApiKey
// @Accept json
// @Produce json
// @Param apikey query string true "API key a validar"
// @Success 200 {object} response.ResponseHTTP
// @Failure 400 {object} response.ResponseHTTP
// @Failure 404 {object} response.ResponseHTTP
// @Router /api/v1/apikey/validate [get]
func (ac *ApiKeyController) ValidateApiKey(c *fiber.Ctx) error {
	apiKey := c.Query("apikey")
	if apiKey == "" {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "API key parameter is required",
			Data:    nil,
		})
	}

	// Buscar la API key en la base de datos
	userApiKey, err := ac.ApiKeyService.GetApiKeyByValue(apiKey)
	if err != nil {
		statusCode := fiber.StatusNotFound
		if err.Error() != "api key not found" {
			statusCode = fiber.StatusInternalServerError
		}

		return c.Status(statusCode).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}

	// Verificar si la API key es válida (no ha expirado)
	if !ac.ApiKeyService.IsApiKeyValid(userApiKey) {
		return c.Status(fiber.StatusUnauthorized).JSON(response.ResponseHTTP{
			Success: false,
			Message: "API key has expired",
			Data:    nil,
		})
	}

	// Preparar respuesta con información de la API key
	responseData := fiber.Map{
		"valid":      true,
		"expires_at": userApiKey.ExpiresAt,
		"user": fiber.Map{
			"id":         userApiKey.User.Id,
			"email":      userApiKey.User.Email,
			"first_name": userApiKey.User.FirstName,
			"last_name":  userApiKey.User.LastName,
		},
		"application": fiber.Map{
			"id":   userApiKey.Application.Id,
			"name": userApiKey.Application.Name,
		},
	}

	return c.Status(fiber.StatusOK).JSON(response.ResponseHTTP{
		Success: true,
		Message: "API key is valid",
		Data:    responseData,
	})
}
