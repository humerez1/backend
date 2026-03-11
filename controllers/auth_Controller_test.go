package controllers

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"

	"strings"
	"templates/controllers/response"
	"templates/models"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Mock de JWT (para evitar dependencias externas)
type mockJWT struct{}

func (j *mockJWT) GenerateJwt(subject string) (string, error) {
	return "fake-jwt-token", nil
}

// Mock del servicio AuthService
type MockAuthService struct {
	User       *models.User
	ShouldFail bool
	WrongPass  bool
}

func (m *MockAuthService) PostRegister(user *models.User) (*models.User, error) {
	return user, nil
}

func (m *MockAuthService) SetPassword(user *models.User, password string) error {
	return nil
}

func (m *MockAuthService) GetByEmail(user *models.User, email string) (*models.User, error) {
	if m.ShouldFail {
		return user, nil // devuelve sin ID
	}
	*user = *m.User
	return user, nil
}

func (m *MockAuthService) GetById(user *models.User, id uint) (*models.User, error) {
	return user, nil
}

func (m *MockAuthService) PutUser(user *models.User) error {
	return nil
}

func (m *MockAuthService) PutPassword(user *models.User) error {
	return nil
}

func (m *MockAuthService) ComparePassword(user *models.User, password string) error {
	if m.WrongPass {
		return fiber.NewError(fiber.StatusBadRequest, "incorrect password")
	}
	return nil
}

// Reemplazo del ApplyJWTStruct real
type applyJWTMock struct{}

func (a *applyJWTMock) GenerateJwt(id string) (string, error) {
	return "mock-token", nil
}

func TestLogin_Success(t *testing.T) {
	app := fiber.New()

	authController := &AuthController{
		AuthService: &MockAuthService{
			User: &models.User{
				Id:       1,
				Email:    "test@example.com",
				Password: "hashed",
			},
		},
	}

	app.Post("/api/login", authController.Login)

	body := map[string]string{
		"email":    "test@example.com",
		"password": "secret",
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewBuffer(b))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Esperado 200, recibido %d", resp.StatusCode)
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	app := fiber.New()

	authController := &AuthController{
		AuthService: &MockAuthService{
			ShouldFail: true,
		},
	}

	app.Post("/api/login", authController.Login)

	body := map[string]string{
		"email":    "notfound@example.com",
		"password": "secret",
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewBuffer(b))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Esperado 400, recibido %d", resp.StatusCode)
	}
}

func TestLogin_IncorrectPassword(t *testing.T) {
	app := fiber.New()

	authController := &AuthController{
		AuthService: &MockAuthService{
			User: &models.User{
				Id:       1,
				Email:    "test@example.com",
				Password: "hashed",
			},
			WrongPass: true,
		},
	}

	app.Post("/api/login", authController.Login)

	body := map[string]string{
		"email":    "test@example.com",
		"password": "wrongpass",
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewBuffer(b))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Esperado 400, recibido %d", resp.StatusCode)
	}
}

func TestLogin_BadBody(t *testing.T) {
	app := fiber.New()

	authController := &AuthController{
		AuthService: &MockAuthService{},
	}

	app.Post("/api/login", authController.Login)

	req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewBuffer([]byte(`{invalid-json}`)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Esperado 400, recibido %d", resp.StatusCode)
	}
}

// Utilidad para iniciar una app de Fiber con el controlador de logout registrado
func setupApp() *fiber.App {
	app := fiber.New()
	authController := &AuthController{}
	app.Post("/api/logout", authController.Logout)
	return app
}

func Test_Logout(t *testing.T) {
	app := setupApp()

	// Simular una solicitud HTTP POST a /api/logout con una cookie "jwt"
	req := httptest.NewRequest(http.MethodPost, "/api/logout", strings.NewReader(""))
	req.AddCookie(&http.Cookie{
		Name:     "jwt",
		Value:    "dummy-token",
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
	})

	// Ejecutar la solicitud
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Errorf("No se pudo ejecutar la solicitud: %v", err)
		return
	}

	// Validar código de respuesta
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Código de estado inesperado: obtuve %d, esperé %d", resp.StatusCode, http.StatusOK)
	}

	// Validar que la cookie "jwt" ha sido eliminada (vencida)
	found := false
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "jwt" {
			found = true
			if cookie.Value != "" {
				t.Errorf("Se esperaba que el valor de la cookie 'jwt' esté vacío, pero fue: %s", cookie.Value)
			}
			if !cookie.Expires.Before(time.Now()) {
				t.Errorf("La cookie 'jwt' no tiene fecha de expiración en el pasado: %s", cookie.Expires.String())
			}
		}
	}
	if !found {
		t.Errorf("La cookie 'jwt' no fue encontrada en la respuesta")
	}
}

// -----------------------------------------------------------------
type MockAuthService1 struct{}

func (m *MockAuthService1) PostRegister(user *models.User) (*models.User, error) {
	return user, nil
}
func (m *MockAuthService1) SetPassword(user *models.User, password string) error {
	return nil
}
func (m *MockAuthService1) GetByEmail(user *models.User, email string) (*models.User, error) {
	return &models.User{Email: email}, nil
}
func (m *MockAuthService1) GetById(user *models.User, id uint) (*models.User, error) {
	return &models.User{
		Id:        id,
		FirstName: "John",
		LastName:  "Doe",
		Email:     "john@example.com",
	}, nil
}
func (m *MockAuthService1) PutUser(user *models.User) error {
	return nil
}
func (m *MockAuthService1) PutPassword(user *models.User) error {
	return nil
}
func (m *MockAuthService1) ComparePassword(user *models.User, password string) error {
	return nil
}

type MockJWT struct{}

func (m *MockJWT) ParseJwt(cookie string) (string, error) {
	return "123", nil
}

func TestAuthController_User(t *testing.T) {
	app := fiber.New()

	// Creamos la instancia del controlador con el servicio mock
	controller := &AuthController{
		AuthService: &MockAuthService1{},
	}

	// Registramos la ruta para testear
	app.Get("/api/user", func(c *fiber.Ctx) error {
		// Simulamos que el controlador use nuestro JWT mock
		// Reemplazamos directamente el ApplyJWT en este caso con un closure adaptado
		// Normalmente usarías interfaces o reestructuración para inyectar esto

		// Este middleware simula el comportamiento del controlador original
		c.Request().Header.SetCookie("jwt", "token123")
		return controller.User(c)
	})

	// Creamos una petición simulada
	req := httptest.NewRequest("GET", "/api/user", nil)
	req.AddCookie(&http.Cookie{
		Name:  "jwt",
		Value: "token123",
	})
	resp, err := app.Test(req)
	if err != nil {
		t.Errorf("No se pudo hacer la solicitud: %v", err)
	}

	// Validamos el status HTTP
	if resp.StatusCode != 200 {
		t.Errorf("Código de estado esperado 200, se obtuvo %d", resp.StatusCode)
	}

	// Validamos el contenido esperado (nombre de usuario)
	buf := new(strings.Builder)
	_, err = io.Copy(buf, resp.Body)
	if err != nil {
		t.Errorf("No se pudo leer el cuerpo de la respuesta: %v", err)
	}

	body := buf.String()
	if !strings.Contains(body, "John") {
		t.Errorf("El cuerpo de la respuesta no contiene el nombre del usuario: %s", body)
	}

	if !strings.Contains(body, "id") {
		t.Fatal("El cuerpo de la respuesta no contiene el ID esperado:", body)
	}
}

// -----------------------------------------------------------------
// MockAuthService implementa AuthServicesInterface
type MockAuthService2 struct {
	UpdateUserCalled bool
	UpdateError      error
}

func (m *MockAuthService2) PostRegister(user *models.User) (*models.User, error) { return nil, nil }
func (m *MockAuthService2) SetPassword(user *models.User, password string) error { return nil }
func (m *MockAuthService2) GetByEmail(user *models.User, email string) (*models.User, error) {
	return user, nil
}
func (m *MockAuthService2) GetById(user *models.User, id uint) (*models.User, error) {
	return user, nil
}
func (m *MockAuthService2) PutUser(user *models.User) error {
	m.UpdateUserCalled = true
	return m.UpdateError
}
func (m *MockAuthService2) PutPassword(user *models.User) error                      { return nil }
func (m *MockAuthService2) ComparePassword(user *models.User, password string) error { return nil }

// MockJWT para reemplazar util.JWTStruct
type MockJWT2 struct{}

func (j *MockJWT2) GenerateJwt(userId uint) (string, error) { return "", nil }
func (j *MockJWT2) ParseJwt(cookie string) (string, error)  { return "123", nil } // simula userId 123

func TestUpdateInfo_Success(t *testing.T) {
	app := fiber.New()

	mockService := &MockAuthService2{}
	controller := &AuthController{
		AuthService: mockService,
	}

	app.Put("/api/users/info", func(c *fiber.Ctx) error {
		// Inyectar el JWT falso
		c.Request().Header.SetCookie("jwt", "mocktoken")
		return controller.UpdateInfo(c)
	})

	payload := map[string]string{
		"first_name": "Alice",
		"last_name":  "Smith",
		"email":      "alice@example.com",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("PUT", "/api/users/info", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{
		Name:  "jwt",
		Value: "mocktoken",
	})

	resp, err := app.Test(req)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	// Validar código 200
	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	// Validar respuesta
	respBody, _ := io.ReadAll(resp.Body)
	var res response.ResponseHTTP
	json.Unmarshal(respBody, &res)

	if !res.Success {
		t.Errorf("Expected success true, got false")
	}
	if res.Message != "User Updated successfully" {
		t.Errorf("Expected message 'User Updated successfully', got '%s'", res.Message)
	}
	if !mockService.UpdateUserCalled {
		t.Errorf("Expected PutUser to be called")
	}
}

func TestUpdateInfo_ErrorFromService(t *testing.T) {
	app := fiber.New()

	mockService := &MockAuthService2{
		UpdateError: errors.New("database error"),
	}
	controller := &AuthController{
		AuthService: mockService,
	}

	app.Put("/api/users/info", func(c *fiber.Ctx) error {
		c.Request().Header.SetCookie("jwt", "mocktoken")
		return controller.UpdateInfo(c)
	})

	payload := map[string]string{
		"first_name": "Bob",
		"last_name":  "Marley",
		"email":      "bob@example.com",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("PUT", "/api/users/info", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{
		Name:  "jwt",
		Value: "mocktoken",
	})

	resp, err := app.Test(req)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}

	respBody, _ := io.ReadAll(resp.Body)
	var res response.ResponseHTTP
	json.Unmarshal(respBody, &res)

	if res.Success {
		t.Errorf("Expected success false, got true")
	}
	if res.Message != "database error" {
		t.Errorf("Expected message 'database error', got '%s'", res.Message)
	}
}

// -----------------------------------------------------------------
// DummyAuthService implementa la interfaz AuthServicesInterface para pruebas
type DummyAuthService struct {
	SetPasswordCalled bool
	PutPasswordCalled bool
	ReturnSetPassword error
	ReturnPutPassword error
}

func (d *DummyAuthService) PostRegister(user *models.User) (*models.User, error) { return nil, nil }
func (d *DummyAuthService) SetPassword(user *models.User, password string) error {
	d.SetPasswordCalled = true
	return d.ReturnSetPassword
}
func (d *DummyAuthService) GetByEmail(user *models.User, email string) (*models.User, error) {
	return nil, nil
}
func (d *DummyAuthService) GetById(user *models.User, id uint) (*models.User, error) { return nil, nil }
func (d *DummyAuthService) PutUser(user *models.User) error                          { return nil }
func (d *DummyAuthService) PutPassword(user *models.User) error {
	d.PutPasswordCalled = true
	return d.ReturnPutPassword
}
func (d *DummyAuthService) ComparePassword(user *models.User, password string) error { return nil }

type DummyJWT struct{}

func (j *DummyJWT) GenerateJwt(id uint) (string, error)           { return "dummy", nil }
func (j *DummyJWT) ParseJwt(token string) (string, error)         { return "1", nil } // simula ID = 1
func (j *DummyJWT) GenerateResetToken(userID uint) string         { return "" }
func (j *DummyJWT) ValidateResetToken(token string) (uint, error) { return 0, nil }

type DummyApplyJWT struct{ JWT *DummyJWT }

func TestUpdatePassword_Success(t *testing.T) {
	app := fiber.New()

	// Setup controller con dependencias falsas
	authController := &AuthController{
		AuthService: &DummyAuthService{},
	}
	app.Put("/api/users/password", func(c *fiber.Ctx) error {
		c.Cookie(&fiber.Cookie{Name: "jwt", Value: "valid-token"})
		return authController.UpdatePassword(c)
	})

	body := map[string]string{
		"password":         "12345678",
		"password_confirm": "12345678",
	}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("PUT", "/api/users/password", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Errorf("Request failed: %v", err)
	}

	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	respBody, _ := io.ReadAll(resp.Body)
	var responseData response.ResponseHTTP
	json.Unmarshal(respBody, &responseData)

	if responseData.Success != true {
		t.Errorf("Expected success true, got false")
	}
}

func TestUpdatePassword_Mismatch(t *testing.T) {
	app := fiber.New()
	authController := &AuthController{
		AuthService: &DummyAuthService{},
	}
	app.Put("/api/users/password", func(c *fiber.Ctx) error {
		c.Cookie(&fiber.Cookie{Name: "jwt", Value: "token"})
		return authController.UpdatePassword(c)
	})

	body := map[string]string{
		"password":         "123",
		"password_confirm": "abc",
	}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("PUT", "/api/users/password", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}
}

func TestUpdatePassword_SetPasswordFails(t *testing.T) {
	app := fiber.New()
	authController := &AuthController{
		AuthService: &DummyAuthService{
			ReturnSetPassword: errors.New("error en SetPassword"),
		},
	}
	app.Put("/api/users/password", func(c *fiber.Ctx) error {
		c.Cookie(&fiber.Cookie{Name: "jwt", Value: "token"})
		return authController.UpdatePassword(c)
	})

	body := map[string]string{
		"password":         "abc123",
		"password_confirm": "abc123",
	}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("PUT", "/api/users/password", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("Expected 400 when SetPassword fails, got %d", resp.StatusCode)
	}
}

func TestUpdatePassword_PutPasswordFails(t *testing.T) {
	app := fiber.New()
	authController := &AuthController{
		AuthService: &DummyAuthService{
			ReturnPutPassword: errors.New("error en PutPassword"),
		},
	}
	app.Put("/api/users/password", func(c *fiber.Ctx) error {
		c.Cookie(&fiber.Cookie{Name: "jwt", Value: "token"})
		return authController.UpdatePassword(c)
	})

	body := map[string]string{
		"password":         "abc123",
		"password_confirm": "abc123",
	}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("PUT", "/api/users/password", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("Expected 400 when PutPassword fails, got %d", resp.StatusCode)
	}
}

// -----------------------------------------------------------------
type MockAuthService4 struct{}

func (m *MockAuthService4) PostRegister(user *models.User) (*models.User, error) {
	user.Id = 1 // simula ID generado
	return user, nil
}

func (m *MockAuthService4) SetPassword(user *models.User, password string) error {
	user.Password = "hashed_password"
	return nil
}

func (m *MockAuthService4) GetByEmail(user *models.User, email string) (*models.User, error) {
	return nil, nil
}

func (m *MockAuthService4) GetById(user *models.User, id uint) (*models.User, error) {
	return nil, nil
}

func (m *MockAuthService4) PutUser(user *models.User) error {
	return nil
}

func (m *MockAuthService4) PutPassword(user *models.User) error {
	return nil
}

func (m *MockAuthService4) ComparePassword(user *models.User, password string) error {
	return nil
}

func TestRegister_Success(t *testing.T) {
	app := fiber.New()
	controller := &AuthController{
		AuthService: &MockAuthService4{},
	}

	app.Post("/register", controller.Register)

	body := map[string]string{
		"first_name":       "John",
		"last_name":        "Doe",
		"email":            "john@example.com",
		"password":         "123456",
		"password_confirm": "123456",
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/register", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Error("Expected no error on request, got:", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	defer resp.Body.Close()
	bodyBytes, _ := io.ReadAll(resp.Body)

	if !strings.Contains(string(bodyBytes), `"success":true`) {
		t.Errorf("Expected success true in response, got: %s", string(bodyBytes))
	}
}

func TestRegister_PasswordMismatch(t *testing.T) {
	app := fiber.New()
	controller := &AuthController{
		AuthService: &MockAuthService4{},
	}

	app.Post("/register", controller.Register)

	body := map[string]string{
		"first_name":       "John",
		"last_name":        "Doe",
		"email":            "john@example.com",
		"password":         "123456",
		"password_confirm": "654321",
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/register", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Error("Expected no error on request, got:", err)
	}

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}

	defer resp.Body.Close()
	bodyBytes, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(bodyBytes), `"passwords do not watch"`) {
		t.Errorf("Expected password mismatch error, got: %s", string(bodyBytes))
	}
}

func TestRegister_InvalidBody(t *testing.T) {
	app := fiber.New()
	controller := &AuthController{
		AuthService: &MockAuthService4{},
	}

	app.Post("/register", controller.Register)

	// invalid body
	req := httptest.NewRequest("POST", "/register", bytes.NewReader([]byte(`invalid`)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Error("Expected no error on request, got:", err)
	}

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}
}
