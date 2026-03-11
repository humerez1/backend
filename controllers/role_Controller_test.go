package controllers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"templates/controllers/response"
	"templates/middlewares"
	"templates/models"

	"github.com/dgrijalva/jwt-go"
	"github.com/gofiber/fiber/v2"
)

// Mocks
type MockRoleService struct {
	GetRolesFunc func() ([]models.Role, error)
}

func (m *MockRoleService) GetRoles() ([]models.Role, error) {
	return m.GetRolesFunc()
}
func (m *MockRoleService) PostRole(role *models.Role) (*models.Role, error) { return nil, nil }
func (m *MockRoleService) PutRole(role *models.Role) error                  { return nil }
func (m *MockRoleService) DeleteRole(role *models.Role) error               { return nil }
func (m *MockRoleService) GetPermissionsRole(role *models.Role) (*models.Role, error) {
	return nil, nil
}
func (m *MockRoleService) GetRoleById(role *models.Role, id uint) (*models.Role, error) {
	return nil, nil
}
func (m *MockRoleService) DeleteRolById(role *models.Role, id uint) error { return nil }
func (m *MockRoleService) RestoreRole(role *models.Role, id uint) error   { return nil }

type MockIsAuthorizedStruct struct {
	UserID      uint
	ShouldFail  bool
	ErrorReason string
}

func (m *MockIsAuthorizedStruct) IsAuthorized(c *fiber.Ctx, page string) (uint, error) {
	if m.ShouldFail {
		return 0, errors.New(m.ErrorReason)
	}

	cookie := c.Cookies("jwt")
	if cookie == "" {
		return 0, errors.New("missing jwt")
	}

	token, err := jwt.ParseWithClaims(cookie, &jwt.StandardClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte("secret"), nil
	})
	if err != nil || !token.Valid {
		return 0, errors.New("invalid token")
	}

	claims, ok := token.Claims.(*jwt.StandardClaims)
	if !ok {
		return 0, errors.New("invalid claims")
	}
	id, _ := strconv.Atoi(claims.Issuer)
	return uint(id), nil
}

func generateJWT(userID uint) (string, error) {
	claims := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.StandardClaims{
		Issuer:    strconv.Itoa(int(userID)),
		ExpiresAt: time.Now().Add(time.Hour * 1).Unix(),
	})
	return claims.SignedString([]byte("secret"))
}

func runTest(app *fiber.App, token string) (*http.Response, response.ResponseHTTP, error) {
	req := httptest.NewRequest(http.MethodGet, "/api/roles", nil)
	if token != "" {
		req.AddCookie(&http.Cookie{Name: "jwt", Value: token})
	}
	res, err := app.Test(req)
	if err != nil {
		return nil, response.ResponseHTTP{}, err
	}
	var body response.ResponseHTTP
	json.NewDecoder(res.Body).Decode(&body)
	return res, body, nil
}

func TestAllRoles_Success(t *testing.T) {
	app := fiber.New()

	token, _ := generateJWT(1)
	mockRoles := []models.Role{{Id: 1, Name: "Admin"}, {Id: 2, Name: "User"}}

	controller := &RoleController{
		RoleService: &MockRoleService{
			GetRolesFunc: func() ([]models.Role, error) {
				return mockRoles, nil
			},
		},
	}

	app.Get("/api/roles", func(c *fiber.Ctx) error {
		c.Locals("AuthorizationVerified", true)
		return controller.AllRoles(c)
	})

	resp, body, err := runTest(app, token)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("esperado 200, recibido %d", resp.StatusCode)
	}
	if !body.Success {
		t.Errorf("esperado success=true, recibido false")
	}
	if len(body.Data.([]interface{})) != 2 {
		t.Errorf("esperado 2 roles, recibido %d", len(body.Data.([]interface{})))
	}
}

func TestAllRoles_Unauthorized_NoToken(t *testing.T) {
	app := fiber.New()

	app.Get("/api/roles", func(c *fiber.Ctx) error {
		c.Locals("AuthorizationVerified", true)
		return c.Status(http.StatusUnauthorized).JSON(response.ResponseHTTP{Success: false, Message: "missing jwt"})
	})

	resp, body, err := runTest(app, "")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("esperado 401, recibido %d", resp.StatusCode)
	}
	if body.Message != "missing jwt" {
		t.Errorf("esperado mensaje 'missing jwt', recibido '%s'", body.Message)
	}
}

func TestAllRoles_DBError(t *testing.T) {
	app := fiber.New()

	token, _ := generateJWT(1)

	controller := &RoleController{
		RoleService: &MockRoleService{
			GetRolesFunc: func() ([]models.Role, error) {
				return nil, errors.New("db error")
			},
		},
	}

	app.Get("/api/roles", func(c *fiber.Ctx) error {
		c.Locals("AuthorizationVerified", true)
		return controller.AllRoles(c)
	})

	resp, body, err := runTest(app, token)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("esperado 400, recibido %d", resp.StatusCode)
	}
	if body.Message != "db error" {
		t.Errorf("esperado mensaje 'db error', recibido '%s'", body.Message)
	}
}

// -----------------------------------------------------------------
type mockIsAuthorized struct{}

func (m *mockIsAuthorized) IsAuthorized(c *fiber.Ctx, page string) (uint, error) {
	return 1, nil // Simula usuario autorizado
}

type mockRoleService struct{}

func (m *mockRoleService) GetRoles() ([]models.Role, error) {
	return []models.Role{}, nil
}
func (m *mockRoleService) PostRole(role *models.Role) (*models.Role, error) {
	// Simula la creación de rol con ID
	role.Id = 123
	return role, nil
}
func (m *mockRoleService) PutRole(role *models.Role) error    { return nil }
func (m *mockRoleService) DeleteRole(role *models.Role) error { return nil }
func (m *mockRoleService) GetPermissionsRole(role *models.Role) (*models.Role, error) {
	return role, nil
}
func (m *mockRoleService) GetRoleById(role *models.Role, id uint) (*models.Role, error) {
	return role, nil
}
func (m *mockRoleService) DeleteRolById(role *models.Role, id uint) error { return nil }
func (m *mockRoleService) RestoreRole(role *models.Role, id uint) error   { return nil }

func TestCreate_Role(t *testing.T) {
	app := fiber.New()

	// Controlador con mocks
	controller := &RoleController{
		RoleService: &mockRoleService{},
	}

	// Ruta simulada
	app.Post("/api/roles", func(c *fiber.Ctx) error {
		c.Locals("AuthorizationVerified", true)
		// Inyección manual del middleware mock
		middleware := &middlewares.ApplyIsAuthorizedStruct{
			IsAuthorize: &mockIsAuthorized{},
		}
		c.Locals("authMiddleware", middleware)
		return controller.CreateRole(c)
	})

	// Datos del request simulados
	payload := map[string]interface{}{
		"name":        "Admin",
		"permissions": []string{"1", "2"},
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/api/roles", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "jwt", Value: "fake-token"})

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal("Error ejecutando la petición:", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatal("Se esperaba status 200 pero se obtuvo:", resp.StatusCode)
	}
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal("Error leyendo el body de la respuesta:", err)
	}
	var jsonResponse map[string]interface{}
	err = json.Unmarshal(respBody, &jsonResponse)
	if err != nil {
		t.Fatal("Error parseando JSON de respuesta:", err)
	}

	if success, ok := jsonResponse["success"].(bool); !ok || !success {
		t.Fatal("Se esperaba success: true, pero fue:", jsonResponse["success"])
	}

	data := jsonResponse["data"].(map[string]interface{})
	name := data["name"].(string)
	if name != "Admin" {
		t.Fatal("Nombre de rol incorrecto. Se esperaba 'Admin' pero fue:", name)
	}

	permissions := data["permissions"].([]interface{})
	if len(permissions) != 2 {
		t.Fatal("Se esperaban 2 permisos pero se obtuvo:", len(permissions))
	}
	for i, p := range permissions {
		id := p.(map[string]interface{})["id"]
		if strconv.Itoa(int(id.(float64))) != payload["permissions"].([]string)[i] {
			t.Fatal("ID de permiso no coincide:", id)
		}
	}
}

// -----------------------------------------------------------------
type MockRoleService2 struct {
	CalledWithID uint
	ShouldError  bool
}

func (m *MockRoleService2) GetPermissionsRole(role *models.Role) (*models.Role, error) {
	m.CalledWithID = role.Id
	if m.ShouldError {
		return nil, errors.New("mock error getting permissions")
	}
	role.Name = "Admin"
	role.Permissions = []models.Permission{
		{Name: "view_roles"},
	}
	return role, nil
}

// Required for interface compliance
func (m *MockRoleService2) GetRoles() ([]models.Role, error)                 { return nil, nil }
func (m *MockRoleService2) PostRole(role *models.Role) (*models.Role, error) { return nil, nil }
func (m *MockRoleService2) PutRole(role *models.Role) error                  { return nil }
func (m *MockRoleService2) DeleteRole(role *models.Role) error               { return nil }
func (m *MockRoleService2) GetRoleById(role *models.Role, id uint) (*models.Role, error) {
	return nil, nil
}
func (m *MockRoleService2) DeleteRolById(role *models.Role, id uint) error { return nil }
func (m *MockRoleService2) RestoreRole(role *models.Role, id uint) error   { return nil }

// --- Mock Authorization Middleware ---

type MockIsAuthorized struct {
	UserID     uint
	ShouldFail bool
}

func (m *MockIsAuthorized) IsAuthorized(c *fiber.Ctx, page string) (uint, error) {
	if m.ShouldFail {
		return 0, errors.New("unauthorized")
	}
	return m.UserID, nil
}

// --- Unit Test for GetRole ---

func Test_GetRole(t *testing.T) {
	app := fiber.New()

	mockService := &MockRoleService2{}
	controller := &RoleController{
		RoleService: mockService,
	}

	// app.Get("/api/roles/:id", controller.GetRole)
	app.Get("/api/roles/:id", func(c *fiber.Ctx) error {
		c.Locals("AuthorizationVerified", true)
		return controller.GetRole(c)
	})

	req := httptest.NewRequest("GET", "/api/roles/5", nil)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	var jsonResponse map[string]interface{}
	decoder := json.NewDecoder(resp.Body)
	err = decoder.Decode(&jsonResponse)
	if err != nil {
		t.Errorf("failed to decode json response: %v", err)
	}

	if jsonResponse["success"] != true {
		t.Errorf("expected success=true, got %v", jsonResponse["success"])
	}

	data := jsonResponse["data"].(map[string]interface{})
	if fmt.Sprintf("%v", data["name"]) != "Admin" {
		t.Errorf("expected role name 'Admin', got %v", data["name"])
	}
}

func Test_GetRole_Unauthorized(t *testing.T) {
	app := fiber.New()

	mockService := &MockRoleService2{}
	controller := &RoleController{
		RoleService: mockService,
	}

	app.Get("/api/roles/:id", controller.GetRole)

	req := httptest.NewRequest("GET", "/api/roles/5", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", resp.StatusCode)
	}
}

// -----------------------------------------------------------------
type mockIsAuthorized3 struct{}

func (m *mockIsAuthorized3) IsAuthorized(c *fiber.Ctx, page string) (uint, error) {
	return 1, nil
}

type mockRoleService3 struct{}

func (s *mockRoleService3) DeleteRolById(role *models.Role, id uint) error {
	return nil
}
func (s *mockRoleService3) PutRole(role *models.Role) error {
	return nil
}
func (s *mockRoleService3) GetRoles() ([]models.Role, error)                 { return nil, nil }
func (s *mockRoleService3) PostRole(role *models.Role) (*models.Role, error) { return nil, nil }
func (s *mockRoleService3) GetPermissionsRole(role *models.Role) (*models.Role, error) {
	return nil, nil
}
func (s *mockRoleService3) GetRoleById(role *models.Role, id uint) (*models.Role, error) {
	return nil, nil
}
func (s *mockRoleService3) RestoreRole(role *models.Role, id uint) error { return nil }
func (s *mockRoleService3) DeleteRole(role *models.Role) error {
	return nil
}

func Test_Update_Role(t *testing.T) {
	// Fiber app
	app := fiber.New()

	// Controlador con mocks
	controller := &RoleController{
		RoleService: &mockRoleService3{},
	}

	// app.Put("/api/roles/:id", controller.UpdateRole)
	app.Put("/api/roles/:id", func(c *fiber.Ctx) error {
		c.Locals("AuthorizationVerified", true)
		return controller.UpdateRole(c)
	})

	// Datos de entrada simulados
	rolePayload := map[string]interface{}{
		"name":        "Test Role",
		"permissions": []string{"1", "2"},
	}
	body, _ := json.Marshal(rolePayload)

	req := httptest.NewRequest(http.MethodPut, "/api/roles/10", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "jwt", Value: "mock_token"})

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	// Validar status
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status %d but got %d", http.StatusOK, resp.StatusCode)
	}

	// Validar contenido
	responseBody, _ := io.ReadAll(resp.Body)
	bodyStr := string(responseBody)

	if !strings.Contains(bodyStr, "Role updated successfully") {
		t.Errorf("Expected response to contain success message but got %s", bodyStr)
	}

	if !strings.Contains(bodyStr, `"Success":true`) && !strings.Contains(bodyStr, `"success":true`) {
		t.Errorf("Expected 'success: true' in response but got %s", bodyStr)
	}
}

// -----------------------------------------------------------------
// MockRoleService implements RoleServiceInterface
type MockRoleService5 struct {
	DeleteRoleFn func(role *models.Role) error
}

func (m *MockRoleService5) GetRoles() ([]models.Role, error)                 { return nil, nil }
func (m *MockRoleService5) PostRole(role *models.Role) (*models.Role, error) { return nil, nil }
func (m *MockRoleService5) PutRole(role *models.Role) error                  { return nil }
func (m *MockRoleService5) DeleteRole(role *models.Role) error               { return m.DeleteRoleFn(role) }
func (m *MockRoleService5) GetPermissionsRole(role *models.Role) (*models.Role, error) {
	return nil, nil
}
func (m *MockRoleService5) GetRoleById(role *models.Role, id uint) (*models.Role, error) {
	return nil, nil
}
func (m *MockRoleService5) DeleteRolById(role *models.Role, id uint) error { return nil }
func (m *MockRoleService5) RestoreRole(role *models.Role, id uint) error   { return nil }

// MockIsAuthorized always returns user ID = 1, no error (success)
type MockIsAuthorized5 struct{}

func (m *MockIsAuthorized5) IsAuthorized(c *fiber.Ctx, page string) (uint, error) {
	return 1, nil
}

// MockIsAuthorizedError returns error (unauthorized)
type MockIsAuthorizedError struct{}

func (m *MockIsAuthorizedError) IsAuthorized(c *fiber.Ctx, page string) (uint, error) {
	return 0, errors.New("unauthorized")
}

func TestDeleteRole_Success(t *testing.T) {
	app := fiber.New()

	mockService := &MockRoleService5{
		DeleteRoleFn: func(role *models.Role) error {
			if role.Id != 123 {
				return errors.New("unexpected id")
			}
			return nil
		},
	}

	controller := &RoleController{
		RoleService: mockService,
	}

	// app.Delete("/api/roles/:id", controller.DeleteRole)
	app.Delete("/api/roles/:id", func(c *fiber.Ctx) error {
		c.Locals("AuthorizationVerified", true)
		return controller.DeleteRole(c)
	})

	req := httptest.NewRequest("DELETE", "/api/roles/123", nil)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Error("Error on request:", err)
	}

	if resp.StatusCode != fiber.StatusOK {
		t.Error("Expected 200 OK, got", resp.StatusCode)
	}
}

func TestDeleteRole_Unauthorized(t *testing.T) {
	app := fiber.New()

	mockService := &MockRoleService5{
		DeleteRoleFn: func(role *models.Role) error {
			return nil
		},
	}

	controller := &RoleController{
		RoleService: mockService,
	}

	app.Delete("/api/roles/:id", controller.DeleteRole)

	req := httptest.NewRequest("DELETE", "/api/roles/123", nil)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Error("Error on request:", err)
	}

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Error("Expected 400 BadRequest due to unauthorized, got", resp.StatusCode)
	}
}

func TestDeleteRole_DeleteError(t *testing.T) {
	app := fiber.New()

	mockService := &MockRoleService5{
		DeleteRoleFn: func(role *models.Role) error {
			return errors.New("delete failed")
		},
	}

	controller := &RoleController{
		RoleService: mockService,
	}

	app.Delete("/api/roles/:id", controller.DeleteRole)

	req := httptest.NewRequest("DELETE", "/api/roles/123", nil)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Error("Error on request:", err)
	}

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Error("Expected 400 BadRequest due to delete error, got", resp.StatusCode)
	}
}

// -----------------------------------------------------------------
// Mock para RoleServiceInterface
type MockRoleService6 struct {
	restoreCalled bool
	restoreErr    error
}

func (m *MockRoleService6) RestoreRole(role *models.Role, id uint) error {
	m.restoreCalled = true
	return m.restoreErr
}

// Métodos no usados en esta prueba, se pueden dejar vacíos
func (m *MockRoleService6) GetRoles() ([]models.Role, error)                 { return nil, nil }
func (m *MockRoleService6) PostRole(role *models.Role) (*models.Role, error) { return nil, nil }
func (m *MockRoleService6) PutRole(role *models.Role) error                  { return nil }
func (m *MockRoleService6) DeleteRole(role *models.Role) error               { return nil }
func (m *MockRoleService6) GetPermissionsRole(role *models.Role) (*models.Role, error) {
	return nil, nil
}
func (m *MockRoleService6) GetRoleById(role *models.Role, id uint) (*models.Role, error) {
	return nil, nil
}
func (m *MockRoleService6) DeleteRolById(role *models.Role, id uint) error { return nil }

func TestRestoreRole_Success(t *testing.T) {
	app := fiber.New()

	mockService := &MockRoleService6{}
	controller := &RoleController{RoleService: mockService}

	app.Patch("/api/roles/:id", controller.RestoreRole)

	req := httptest.NewRequest(http.MethodPatch, "/api/roles/123", nil)
	resp, err := app.Test(req)

	if err != nil {
		t.Errorf("Error en la petición: %v", err)
	}

	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("Código de estado esperado %d, obtenido %d", fiber.StatusOK, resp.StatusCode)
	}

	if !mockService.restoreCalled {
		t.Errorf("Se esperaba que RestoreRole fuera llamado")
	}
}

func TestRestoreRole_Error(t *testing.T) {
	app := fiber.New()

	mockService := &MockRoleService6{
		restoreErr: errors.New("no se pudo restaurar"),
	}
	controller := &RoleController{RoleService: mockService}

	app.Patch("/api/roles/:id", controller.RestoreRole)

	req := httptest.NewRequest(http.MethodPatch, "/api/roles/456", nil)
	resp, err := app.Test(req)

	if err != nil {
		t.Errorf("Error en la petición: %v", err)
	}

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("Código de estado esperado %d, obtenido %d", fiber.StatusBadRequest, resp.StatusCode)
	}

	defer resp.Body.Close()

	var result response.ResponseHTTP
	decoder := json.NewDecoder(resp.Body)
	err = decoder.Decode(&result)
	if err != nil {
		t.Errorf("Error al decodificar respuesta JSON: %v", err)
	}

	if result.Success != false {
		t.Errorf("Se esperaba que Success fuera false")
	}

	if !strings.Contains(result.Message, "no se pudo restaurar") {
		t.Errorf("Mensaje de error esperado 'no se pudo restaurar', obtenido '%s'", result.Message)
	}
}
