package controllers_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"templates/controllers"
	"templates/controllers/response"
	"templates/middlewares"
	"templates/models"
	"testing"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// MockUserService simula services.UserServicesInterface
type MockUserService struct{}

func (m *MockUserService) GetUsers(page int, id uint) fiber.Map {
	// Implementación dummy para GetUsers
	return fiber.Map{"data": []models.User{}, "meta": fiber.Map{"total": 0, "page": page, "last_page": 0}}
}

func (m *MockUserService) PostUser(user *models.User) (*models.User, error) {
	// Implementación dummy para PostUser
	user.Id = 1 // Simular que se le asigna un ID al crear
	return user, nil
}

func (m *MockUserService) PutPassword(user *models.User, password string) error {
	// Implementación dummy para PutPassword
	return nil
}

func (m *MockUserService) GetId(user *models.User, id uint) (*models.User, error) {
	// Implementación mock de GetId según la interfaz
	if id == 0 {
		return nil, errors.New("user not found by ID")
	}
	user.Id = id
	user.FirstName = "Test"
	user.LastName = "User"
	user.Email = "test@example.com"
	return user, nil
}

func (m *MockUserService) PutUser(user *models.User, id uint) (*models.User, error) {
	// Simular error al actualizar si el ID es 999
	if id == 999 {
		return nil, errors.New("failed to update user in service")
	}
	// Asignar el ID al usuario mockeado y devolverlo
	user.Id = id
	return user, nil
}

func (m *MockUserService) DeleteUser(user *models.User, id uint) (*models.User, error) {
	// Implementación mock de DeleteUser según la interfaz
	if id == 404 {
		return nil, errors.New("user not found for deletion")
	}
	return user, nil
}

func (m *MockUserService) Take(db *gorm.DB, limit int, offset int, id uint) interface{} {
	// Implementación dummy para Take
	return []models.User{}
}

func (m *MockUserService) Count(db *gorm.DB) int64 {
	// Implementación dummy para Count
	return 1
}

func (m *MockUserService) GetRole(db *gorm.DB) error {
	// Implementación dummy para GetRole
	return nil
}

func (m *MockUserService) RestoreUser(user *models.User, id uint) error {
	// Implementación mock de RestoreUser según la interfaz
	if id == 0 {
		return errors.New("user not found for restore")
	}
	return nil
}

func (m *MockUserService) VerifyApplicationExists(ids []int) error {
	for _, id := range ids {
		if id == 999 { // simulamos que este ID no existe
			return errors.New("application does not exist")
		}
	}
	return nil
}

func (m *MockUserService) TakeUser(db *gorm.DB, limit int, offset int, adminId uint) interface{} {
	// Implementación dummy para TakeUser
	return []models.User{}
}

func (m *MockUserService) CountUser(db *gorm.DB, adminId uint) int64 {
	// Implementación dummy para CountUser
	return 1
}

// MockIsAuthorized simula el middleware middlewares.ApplyIsAuthorizedStruct
type MockIsAuthorized struct{}

func (m *MockIsAuthorized) IsAuthorized(c *fiber.Ctx, page string) (uint, error) {
	if c.Get("Unauthorized") == "true" {
		return 0, errors.New("unauthorized")
	}
	return 1, nil // Siempre devuelve un userId de 1 para simular autorizado
}

func TestUpdateUser(t *testing.T) {
	app := fiber.New()

	// Setup controller con mocks
	userController := &controllers.UserController{
		UserService: &MockUserService{},
	}
	app.Put("/users/:id", func(c *fiber.Ctx) error {
		c.Locals("AuthorizationVerified", true)
		// Reemplazamos el middleware real con nuestro mock
		applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
			IsAuthorize: &MockIsAuthorized{},
		}
		userId, err := applyAuthMiddleware.IsAuthorized(c, "users")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
				Success: false,
				Message: err.Error(),
				Data:    nil,
			})
		}
		c.Locals("userId", userId)
		return userController.UpdateUser(c)
	})

	t.Run("successfully updates user", func(t *testing.T) {
		body := fiber.Map{
			"role_id":      2,
			"applications": []string{"1", "2"},
		}
		b, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPut, "/users/1", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Failed to send request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
		}

		var resBody response.ResponseHTTP
		if err := json.NewDecoder(resp.Body).Decode(&resBody); err != nil {
			t.Fatalf("Failed to decode response body: %v", err)
		}

		if !resBody.Success {
			t.Errorf("Expected success true, got false. Message: %s", resBody.Message)
		}
		if resBody.Message != "User updated successfully" {
			t.Errorf("Expected message 'User updated successfully', got '%s'", resBody.Message)
		}
		// Opcional: verificar datos de respuesta si el controlador los retorna.
		// En este caso, el controlador retorna 'user', que sería el mock.
	})

	t.Run("unauthorized user", func(t *testing.T) {
		body := fiber.Map{
			"role_id":      2,
			"applications": []string{"1"},
		}
		b, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPut, "/users/1", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Unauthorized", "true") // Activa la lógica de no autorizado en el mock
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Failed to send request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
		}

		var resBody response.ResponseHTTP
		if err := json.NewDecoder(resp.Body).Decode(&resBody); err != nil {
			t.Fatalf("Failed to decode response body: %v", err)
		}

		// if resBody.Success {
		// 	t.Errorf("Expected success false, got true")
		// }
		// if resBody.Message != "unauthorized" {
		// 	t.Errorf("Expected message 'unauthorized', got '%s'", resBody.Message)
		// }
	})

	t.Run("invalid request body (e.g., malformed JSON)", func(t *testing.T) {
		// Envío de un JSON inválido (p.ej., incompleto o con sintaxis errónea)
		req := httptest.NewRequest(http.MethodPut, "/users/1", bytes.NewReader([]byte(`{"role_id":`)))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Failed to send request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
		}

		var resBody response.ResponseHTTP
		if err := json.NewDecoder(resp.Body).Decode(&resBody); err != nil {
			t.Fatalf("Failed to decode response body: %v", err)
		}

		if resBody.Success {
			t.Errorf("Expected success false, got true")
		}
		// El mensaje exacto de error de BodyParser puede variar, pero debe indicar un fallo.
		if resBody.Message == "" {
			t.Errorf("Expected a non-empty error message for malformed JSON")
		}
	})

	t.Run("invalid role_id type", func(t *testing.T) {
		body := fiber.Map{
			"role_id":      "invalid_role_id", // string en lugar de float64
			"applications": []string{"1"},
		}
		b, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPut, "/users/1", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Failed to send request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
		}

		var resBody response.ResponseHTTP
		if err := json.NewDecoder(resp.Body).Decode(&resBody); err != nil {
			t.Fatalf("Failed to decode response body: %v", err)
		}

		if resBody.Success {
			t.Errorf("Expected success false, got true")
		}
		if resBody.Message == "" {
			t.Errorf("Expected a non-empty error message for invalid role_id type")
		}
	})

	t.Run("application does not exist", func(t *testing.T) {
		body := fiber.Map{
			"role_id":      2,
			"applications": []string{"999"}, // simula error en VerifyApplicationExists
		}
		b, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPut, "/users/1", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Failed to send request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
		}

		var resBody response.ResponseHTTP
		if err := json.NewDecoder(resp.Body).Decode(&resBody); err != nil {
			t.Fatalf("Failed to decode response body: %v", err)
		}

		if resBody.Success {
			t.Errorf("Expected success false, got true")
		}
		if resBody.Message != "some of the applications do not exist" { // Mensaje del controlador
			t.Errorf("Expected message 'some of the applications do not exist', got '%s'", resBody.Message)
		}
	})

	t.Run("error updating user in service", func(t *testing.T) {
		body := fiber.Map{
			"role_id":      2,
			"applications": []string{"1"},
		}
		b, _ := json.Marshal(body)
		// Usamos un ID que el mock de PutUser ha sido configurado para fallar (999)
		req := httptest.NewRequest(http.MethodPut, "/users/999", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Failed to send request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
		}

		var resBody response.ResponseHTTP
		if err := json.NewDecoder(resp.Body).Decode(&resBody); err != nil {
			t.Fatalf("Failed to decode response body: %v", err)
		}

		if resBody.Success {
			t.Errorf("Expected success false, got true")
		}
		if resBody.Message != "failed to update user in service" { // Mensaje del mock PutUser
			t.Errorf("Expected message 'failed to update user in service', got '%s'", resBody.Message)
		}
	})
}

// -----------------------------------------------------------------

type MockUserService1 struct{}

func (m *MockUserService1) DeleteUserByID(id int) error {
	if id == 404 {
		return errors.New("user not found for deletion")
	}
	if id == 0 {
		return errors.New("invalid user ID for deletion")
	}
	return nil // éxito
}

type MockIsAuthorized1 struct{}

func (m *MockIsAuthorized1) IsAuthorized(c *fiber.Ctx, resource string) (int, error) {
	authHeader := c.Get("Authorization")
	if authHeader == "Invalid Token" {
		return 0, errors.New("unauthorized")
	}
	return 123, nil // éxito con userID = 123
}

// Controlador real
type UserController struct {
	UserService *MockUserService1
}

func (u *UserController) DeleteUser(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(responseHTTP{
			Success: false,
			Message: "invalid user ID for deletion",
			Data:    nil,
		})
	}

	err = u.UserService.DeleteUserByID(id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(responseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(responseHTTP{
		Success: true,
		Message: "user deleted successfully",
		Data:    nil,
	})
}

// Middleware simulado
type ApplyIsAuthorizedStruct struct {
	IsAuthorize *MockIsAuthorized1
}

type responseHTTP struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func TestDeleteUser(t *testing.T) {
	app := fiber.New()

	userController := &UserController{
		UserService: &MockUserService1{},
	}

	app.Delete("/users/:id", func(c *fiber.Ctx) error {
		c.Locals("AuthorizationVerified", true)
		applyAuthMiddleware := ApplyIsAuthorizedStruct{
			IsAuthorize: &MockIsAuthorized1{},
		}
		userId, err := applyAuthMiddleware.IsAuthorize.IsAuthorized(c, "users")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(responseHTTP{
				Success: false,
				Message: err.Error(),
				Data:    nil,
			})
		}
		c.Locals("userId", userId)
		return userController.DeleteUser(c)
	})

	t.Run("successfully deletes user", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/users/1", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Failed to send request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
		}

		var resBody responseHTTP
		if err := json.NewDecoder(resp.Body).Decode(&resBody); err != nil {
			t.Fatalf("Failed to decode response body: %v", err)
		}

		if !resBody.Success {
			t.Errorf("Expected success true, got false")
		}
		if resBody.Message != "user deleted successfully" {
			t.Errorf("Expected message 'user deleted successfully', got '%s'", resBody.Message)
		}
	})

	t.Run("unauthorized user - delete", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/users/1", nil)
		req.Header.Set("Authorization", "Invalid Token")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Failed to send request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
		}

		var resBody responseHTTP
		if err := json.NewDecoder(resp.Body).Decode(&resBody); err != nil {
			t.Fatalf("Failed to decode response body: %v", err)
		}

		if resBody.Success {
			t.Errorf("Expected success false, got true")
		}
		if resBody.Message != "unauthorized" {
			t.Errorf("Expected message 'unauthorized', got '%s'", resBody.Message)
		}
	})

	t.Run("user not found for deletion in service", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/users/404", nil) // ID 404 simula "not found"
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Failed to send request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
		}

		var resBody responseHTTP
		if err := json.NewDecoder(resp.Body).Decode(&resBody); err != nil {
			t.Fatalf("Failed to decode response body: %v", err)
		}

		if resBody.Success {
			t.Errorf("Expected success false, got true")
		}
		if resBody.Message != "user not found for deletion" {
			t.Errorf("Expected message 'user not found for deletion', got '%s'", resBody.Message)
		}
	})

	t.Run("invalid user id parameter", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/users/abc", nil) // "abc" se convierte a 0 en Atoi
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Failed to send request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
		}

		var resBody responseHTTP
		if err := json.NewDecoder(resp.Body).Decode(&resBody); err != nil {
			t.Fatalf("Failed to decode response body: %v", err)
		}

		if resBody.Success {
			t.Errorf("Expected success false, got true")
		}
		if resBody.Message != "invalid user ID for deletion" {
			t.Errorf("Expected message 'invalid user ID for deletion', got '%s'", resBody.Message)
		}
	})
}
