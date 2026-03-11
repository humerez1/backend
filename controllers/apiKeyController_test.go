package controllers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"templates/controllers/response"
	"templates/dto"
	"templates/models"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

// Mock del servicio ApiKeyService
type MockApiKeyService struct {
	ShouldFailGenerate     bool
	ShouldFailValidate     bool
	ShouldFailGetByValue   bool
	ShouldReturnExpiredKey bool
	GenerateError          error
	ValidateError          error
	GetByValueError        error
	MockUserApiKey         *models.UserApiKey
}

func (m *MockApiKeyService) GenerateApiKey(email string, appName string) (*models.UserApiKey, error) {
	if m.ShouldFailGenerate {
		if m.GenerateError != nil {
			return nil, m.GenerateError
		}
		return nil, errors.New("failed to generate api key")
	}

	return &models.UserApiKey{
		Id:            1,
		UserId:        1,
		ApplicationId: 1,
		ApiKey:        "test-api-key-123",
		ExpiresAt:     time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC),
		User: models.User{
			Id:        1,
			FirstName: "Test",
			LastName:  "User",
			Email:     email,
		},
		Application: models.Application{
			Id:   1,
			Name: appName,
		},
	}, nil
}

func (m *MockApiKeyService) ValidateUserAndApp(email string, appName string) (*models.User, *models.Application, error) {
	if m.ShouldFailValidate {
		return nil, nil, errors.New("validation failed")
	}

	return &models.User{
			Id:        1,
			FirstName: "Test",
			LastName:  "User",
			Email:     email,
		}, &models.Application{
			Id:   1,
			Name: appName,
		}, nil
}

func (m *MockApiKeyService) CreateUserApiKey(userId uint, applicationId uint, apiKey string) (*models.UserApiKey, error) {
	return &models.UserApiKey{
		Id:            1,
		UserId:        userId,
		ApplicationId: applicationId,
		ApiKey:        apiKey,
		ExpiresAt:     time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC),
	}, nil
}

func (m *MockApiKeyService) GetApiKeyByValue(apiKey string) (*models.UserApiKey, error) {
	if m.ShouldFailGetByValue {
		if m.GetByValueError != nil {
			return nil, m.GetByValueError
		}
		return nil, errors.New("api key not found")
	}

	expiresAt := time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)
	if m.ShouldReturnExpiredKey {
		expiresAt = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	}

	return &models.UserApiKey{
		Id:            1,
		UserId:        1,
		ApplicationId: 1,
		ApiKey:        apiKey,
		ExpiresAt:     expiresAt,
		User: models.User{
			Id:        1,
			FirstName: "Test",
			LastName:  "User",
			Email:     "test@example.com",
		},
		Application: models.Application{
			Id:   1,
			Name: "test-app",
		},
	}, nil
}

func (m *MockApiKeyService) IsApiKeyValid(userApiKey *models.UserApiKey) bool {
	return time.Now().Before(userApiKey.ExpiresAt)
}

func (m *MockApiKeyService) CreateUserIfNotExists(email string) (*models.User, error) {
	return &models.User{
		Id:        1,
		FirstName: "Test",
		LastName:  "User",
		Email:     email,
	}, nil
}

func (m *MockApiKeyService) CreateApplicationIfNotExists(appName string) (*models.Application, error) {
	return &models.Application{
		Id:   1,
		Name: appName,
	}, nil
}

func (m *MockApiKeyService) GetOrCreateUserAndApp(email string, appName string) (*models.User, *models.Application, error) {
	return &models.User{
			Id:        1,
			FirstName: "Test",
			LastName:  "User",
			Email:     email,
		}, &models.Application{
			Id:   1,
			Name: appName,
		}, nil
}

type ApiKeyControllerTestSuite struct {
	suite.Suite
	app         *fiber.App
	controller  *ApiKeyController
	mockService *MockApiKeyService
}

func (suite *ApiKeyControllerTestSuite) SetupTest() {
	suite.app = fiber.New()
	suite.mockService = &MockApiKeyService{}
	suite.controller = &ApiKeyController{
		ApiKeyService: suite.mockService,
	}

	// Configurar rutas
	suite.app.Post("/api/v1/apikey/generate", suite.controller.GenerateApiKey)
	suite.app.Get("/api/v1/apikey/validate", suite.controller.ValidateApiKey)
}

func (suite *ApiKeyControllerTestSuite) TestGenerateApiKey_Success() {
	// Preparar datos de prueba
	requestData := dto.ApiKeyRequest{
		Email: "test@example.com",
		App:   "test-app",
	}

	requestBody, _ := json.Marshal(requestData)

	// Crear request
	req := httptest.NewRequest("POST", "/api/v1/apikey/generate", bytes.NewReader(requestBody))
	req.Header.Set("Content-Type", "application/json")

	// Ejecutar request
	resp, err := suite.app.Test(req)
	suite.NoError(err)

	// Verificar response
	suite.Equal(http.StatusOK, resp.StatusCode)

	// Decodificar respuesta
	var response response.ResponseHTTP
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.True(response.Success)
	suite.Equal("API key generated successfully (user and/or application created if needed)", response.Message)
	suite.NotNil(response.Data)

	// Verificar estructura de datos
	data := response.Data.(map[string]interface{})
	suite.NotEmpty(data["api_key"])
	suite.NotNil(data["user"])
	suite.NotNil(data["application"])
}

func (suite *ApiKeyControllerTestSuite) TestGenerateApiKey_InvalidJSON() {
	// Crear request con JSON inválido
	req := httptest.NewRequest("POST", "/api/v1/apikey/generate", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")

	// Ejecutar request
	resp, err := suite.app.Test(req)
	suite.NoError(err)

	// Verificar response
	suite.Equal(http.StatusBadRequest, resp.StatusCode)

	// Decodificar respuesta
	var response response.ResponseHTTP
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.False(response.Success)
	suite.Equal("Invalid request format", response.Message)
}

func (suite *ApiKeyControllerTestSuite) TestGenerateApiKey_MissingEmail() {
	// Preparar datos de prueba sin email
	requestData := dto.ApiKeyRequest{
		App: "test-app",
	}

	requestBody, _ := json.Marshal(requestData)

	// Crear request
	req := httptest.NewRequest("POST", "/api/v1/apikey/generate", bytes.NewReader(requestBody))
	req.Header.Set("Content-Type", "application/json")

	// Ejecutar request
	resp, err := suite.app.Test(req)
	suite.NoError(err)

	// Verificar response
	suite.Equal(http.StatusBadRequest, resp.StatusCode)

	// Decodificar respuesta
	var response response.ResponseHTTP
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.False(response.Success)
	suite.Equal("Email and app are required fields", response.Message)
}

func (suite *ApiKeyControllerTestSuite) TestGenerateApiKey_MissingApp() {
	// Preparar datos de prueba sin app
	requestData := dto.ApiKeyRequest{
		Email: "test@example.com",
	}

	requestBody, _ := json.Marshal(requestData)

	// Crear request
	req := httptest.NewRequest("POST", "/api/v1/apikey/generate", bytes.NewReader(requestBody))
	req.Header.Set("Content-Type", "application/json")

	// Ejecutar request
	resp, err := suite.app.Test(req)
	suite.NoError(err)

	// Verificar response
	suite.Equal(http.StatusBadRequest, resp.StatusCode)

	// Decodificar respuesta
	var response response.ResponseHTTP
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.False(response.Success)
	suite.Equal("Email and app are required fields", response.Message)
}

func (suite *ApiKeyControllerTestSuite) TestGenerateApiKey_ServiceError() {
	// Configurar mock para que falle
	suite.mockService.ShouldFailGenerate = true
	suite.mockService.GenerateError = errors.New("service error")

	// Preparar datos de prueba
	requestData := dto.ApiKeyRequest{
		Email: "test@example.com",
		App:   "test-app",
	}

	requestBody, _ := json.Marshal(requestData)

	// Crear request
	req := httptest.NewRequest("POST", "/api/v1/apikey/generate", bytes.NewReader(requestBody))
	req.Header.Set("Content-Type", "application/json")

	// Ejecutar request
	resp, err := suite.app.Test(req)
	suite.NoError(err)

	// Verificar response
	suite.Equal(http.StatusInternalServerError, resp.StatusCode)

	// Decodificar respuesta
	var response response.ResponseHTTP
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.False(response.Success)
	suite.Equal("service error", response.Message)
}

func (suite *ApiKeyControllerTestSuite) TestValidateApiKey_Success() {
	// Crear request
	req := httptest.NewRequest("GET", "/api/v1/apikey/validate?apikey=test-api-key-123", nil)

	// Ejecutar request
	resp, err := suite.app.Test(req)
	suite.NoError(err)

	// Verificar response
	suite.Equal(http.StatusOK, resp.StatusCode)

	// Decodificar respuesta
	var response response.ResponseHTTP
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.True(response.Success)
	suite.Equal("API key is valid", response.Message)
	suite.NotNil(response.Data)

	// Verificar estructura de datos
	data := response.Data.(map[string]interface{})
	suite.Equal(true, data["valid"])
	suite.NotNil(data["user"])
	suite.NotNil(data["application"])
}

func (suite *ApiKeyControllerTestSuite) TestValidateApiKey_MissingParameter() {
	// Crear request sin parámetro apikey
	req := httptest.NewRequest("GET", "/api/v1/apikey/validate", nil)

	// Ejecutar request
	resp, err := suite.app.Test(req)
	suite.NoError(err)

	// Verificar response
	suite.Equal(http.StatusBadRequest, resp.StatusCode)

	// Decodificar respuesta
	var response response.ResponseHTTP
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.False(response.Success)
	suite.Equal("API key parameter is required", response.Message)
}

func (suite *ApiKeyControllerTestSuite) TestValidateApiKey_NotFound() {
	// Configurar mock para que no encuentre la API key
	suite.mockService.ShouldFailGetByValue = true
	suite.mockService.GetByValueError = errors.New("api key not found")

	// Crear request
	req := httptest.NewRequest("GET", "/api/v1/apikey/validate?apikey=non-existent-key", nil)

	// Ejecutar request
	resp, err := suite.app.Test(req)
	suite.NoError(err)

	// Verificar response
	suite.Equal(http.StatusNotFound, resp.StatusCode)

	// Decodificar respuesta
	var response response.ResponseHTTP
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.False(response.Success)
	suite.Equal("api key not found", response.Message)
}

func (suite *ApiKeyControllerTestSuite) TestValidateApiKey_Expired() {
	// Configurar mock para que retorne una API key expirada
	suite.mockService.ShouldReturnExpiredKey = true

	// Crear request
	req := httptest.NewRequest("GET", "/api/v1/apikey/validate?apikey=expired-key", nil)

	// Ejecutar request
	resp, err := suite.app.Test(req)
	suite.NoError(err)

	// Verificar response
	suite.Equal(http.StatusUnauthorized, resp.StatusCode)

	// Decodificar respuesta
	var response response.ResponseHTTP
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.False(response.Success)
	suite.Equal("API key has expired", response.Message)
}

func (suite *ApiKeyControllerTestSuite) TestValidateApiKey_ServiceError() {
	// Configurar mock para que falle con error diferente a "not found"
	suite.mockService.ShouldFailGetByValue = true
	suite.mockService.GetByValueError = errors.New("database connection error")

	// Crear request
	req := httptest.NewRequest("GET", "/api/v1/apikey/validate?apikey=test-key", nil)

	// Ejecutar request
	resp, err := suite.app.Test(req)
	suite.NoError(err)

	// Verificar response
	suite.Equal(http.StatusInternalServerError, resp.StatusCode)

	// Decodificar respuesta
	var response response.ResponseHTTP
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.False(response.Success)
	suite.Equal("database connection error", response.Message)
}

// Función para ejecutar todas las pruebas
func TestApiKeyControllerTestSuite(t *testing.T) {
	suite.Run(t, new(ApiKeyControllerTestSuite))
}

// Pruebas adicionales para casos específicos
func TestApiKeyController_EdgeCases(t *testing.T) {
	app := fiber.New()
	mockService := &MockApiKeyService{}
	controller := &ApiKeyController{
		ApiKeyService: mockService,
	}

	app.Post("/generate", controller.GenerateApiKey)
	app.Get("/validate", controller.ValidateApiKey)

	// Prueba con email vacío pero presente
	t.Run("EmptyEmail", func(t *testing.T) {
		requestData := dto.ApiKeyRequest{
			Email: "",
			App:   "test-app",
		}
		requestBody, _ := json.Marshal(requestData)
		req := httptest.NewRequest("POST", "/generate", bytes.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	// Prueba con app vacío pero presente
	t.Run("EmptyApp", func(t *testing.T) {
		requestData := dto.ApiKeyRequest{
			Email: "test@example.com",
			App:   "",
		}
		requestBody, _ := json.Marshal(requestData)
		req := httptest.NewRequest("POST", "/generate", bytes.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	// Prueba con parámetro apikey vacío
	t.Run("EmptyApiKeyParameter", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/validate?apikey=", nil)

		resp, err := app.Test(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	// Prueba con JSON muy grande
	t.Run("LargeJSON", func(t *testing.T) {
		largeString := string(make([]byte, 10000))
		requestData := dto.ApiKeyRequest{
			Email: largeString + "@example.com",
			App:   "test-app",
		}
		requestBody, _ := json.Marshal(requestData)
		req := httptest.NewRequest("POST", "/generate", bytes.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		assert.NoError(t, err)
		// Debería procesarse normalmente si el JSON es válido
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}

// Benchmark para medir rendimiento
func BenchmarkGenerateApiKey(b *testing.B) {
	app := fiber.New()
	mockService := &MockApiKeyService{}
	controller := &ApiKeyController{
		ApiKeyService: mockService,
	}

	app.Post("/generate", controller.GenerateApiKey)

	requestData := dto.ApiKeyRequest{
		Email: "test@example.com",
		App:   "test-app",
	}
	requestBody, _ := json.Marshal(requestData)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("POST", "/generate", bytes.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")
		_, _ = app.Test(req)
	}
}

func BenchmarkValidateApiKey(b *testing.B) {
	app := fiber.New()
	mockService := &MockApiKeyService{}
	controller := &ApiKeyController{
		ApiKeyService: mockService,
	}

	app.Get("/validate", controller.ValidateApiKey)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("GET", "/validate?apikey=test-key", nil)
		_, _ = app.Test(req)
	}
}
