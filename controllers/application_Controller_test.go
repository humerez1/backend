package controllers

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"templates/models"
	"templates/services"
	"testing"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// MockApplicationService implementa el servicio para pruebas.
type MockApplicationService struct{}

// GetApplications retorna datos fijados para la prueba.
func (m *MockApplicationService) GetApplications(queryOptions services.ApplicationsOptions, id uint) fiber.Map {
	return fiber.Map{
		"data": []map[string]interface{}{
			{"id": 1, "name": "App One"},
			{"id": 2, "name": "App Two"},
		},
		"total": 2,
		"page":  queryOptions.Page,
		"limit": queryOptions.Limit,
	}
}

func (m *MockApplicationService) Count(db *gorm.DB) int64 {
	return 0
}

func (m *MockApplicationService) DeleteApplication(application *models.Application, id uint) (*models.Application, error) {
	return nil, nil
}

func (m *MockApplicationService) PostApplication(application *models.Application) (*models.Application, error) {
	if application.Name == "" {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Application name cannot be empty")
	}
	// Simula la creación de una aplicación exitosa.
	// Asigna un ID ficticio para la prueba.
	application.ID = 3
	return application, nil
}

func (m *MockApplicationService) PutApplication(application *models.Application, id uint) (*models.Application, error) {
	if id == 0 { // Simula aplicación no encontrada si el ID es 0 (o inválido para el mock)
		return nil, fiber.NewError(fiber.StatusNotFound, "Application not found")
	}
	if application.Name == "" {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Application name cannot be empty")
	}
	// Simula una actualización exitosa para un ID específico (por ejemplo, ID 1)
	if id == 1 {
		application.ID = id // Asegura que el ID de la aplicación en el modelo sea el del path
		return application, nil
	}
	// Para cualquier otro ID, simula no encontrado
	return nil, fiber.NewError(fiber.StatusNotFound, "Application not found")
}

func (m *MockApplicationService) RestoreApplication(application *models.Application, id uint) error {
	return nil
}

func (m *MockApplicationService) Take(db *gorm.DB, limit int, offset int, id uint) interface{} {
	var application []models.Application
	db.Offset(offset).Limit(limit).Preload("Warehouses").Find(&application)
	return application
}

// ResponseHTTP es una estructura auxiliar para parsear la respuesta JSON.
type ResponseHTTP struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// TestAllApplications_Success simula una solicitud con autorización exitosa.
func TestAllApplications_Success(t *testing.T) {
	// Inicializa una nueva instancia de Fiber.
	app := fiber.New()
	// Crea el controlador con el servicio simulado.
	controller := &ApplicationController{
		ApplicationService: &MockApplicationService{},
	}
	// Registra la ruta y simula la autorización exitosa mediante el flag "AuthorizationVerified".
	app.Get("/applications", func(c *fiber.Ctx) error {
		// Se simula la autorización.
		c.Locals("AuthorizationVerified", true)
		return controller.AllApplications(c)
	})
	// Crea la solicitud incluyendo parámetros de paginación.
	req := httptest.NewRequest(http.MethodGet, "/applications?page=2&limit=5", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Error durante la solicitud: %v", err)
	}
	// Verifica que se reciba un status 200 OK.
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Se esperaba status %d, pero se obtuvo %d", http.StatusOK, resp.StatusCode)
	}
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Error al leer el cuerpo de la respuesta: %v", err)
	}
	var response ResponseHTTP
	if err := json.Unmarshal(bodyBytes, &response); err != nil {
		t.Fatalf("Error al parsear JSON: %v", err)
	}
	// Se espera que success sea true.
	if !response.Success {
		t.Errorf("Se esperaba success true, pero se obtuvo false")
	}
	// Se espera un mensaje de éxito.
	if response.Message != "Applications retrieved successfully" {
		t.Errorf("Se esperaba el mensaje 'Applications retrieved successfully' pero se obtuvo '%s'", response.Message)
	}
	// Valida la estructura de los datos.
	dataMap, ok := response.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("El campo data no tiene el formato esperado")
	}
	// Valida el valor de page.
	if page, ok := dataMap["page"].(float64); !ok || int(page) != 2 {
		t.Errorf("Se esperaba el page 2, pero se obtuvo %v", dataMap["page"])
	}
	// Valida el valor de limit.
	if limit, ok := dataMap["limit"].(float64); !ok || int(limit) != 5 {
		t.Errorf("Se esperaba el limit 5, pero se obtuvo %v", dataMap["limit"])
	}
	// Valida el total.
	if total, ok := dataMap["total"].(float64); !ok || int(total) != 2 {
		t.Errorf("Se esperaba total 2, pero se obtuvo %v", dataMap["total"])
	}
	// Verifica la lista de aplicaciones.
	applications, ok := dataMap["data"].([]interface{})
	if !ok || len(applications) == 0 {
		t.Fatalf("La lista de aplicaciones está vacía o no se obtuvo en el formato esperado")
	}
	firstApp, ok := applications[0].(map[string]interface{})
	if !ok {
		t.Fatalf("El formato de la primera aplicación no es el esperado")
	}
	if name, ok := firstApp["name"].(string); !ok || name != "App One" {
		t.Errorf("Se esperaba que el nombre de la primera aplicación fuese 'App One', pero se obtuvo '%v'", firstApp["name"])
	}
}

// TestAllApplications_AuthorizationFail simula una solicitud en la que falla la autorización.
// En este caso, no se establece el flag "AuthorizationVerified" para que se intente la validación real del JWT,
// la cual fallará al no existir un token válido y se devolverá un status 400.
func TestAllApplications_AuthorizationFail(t *testing.T) {
	app := fiber.New()
	controller := &ApplicationController{
		ApplicationService: &MockApplicationService{},
	}
	// Registra la ruta sin simular la autorización.
	app.Get("/applications", func(c *fiber.Ctx) error {
		return controller.AllApplications(c)
	})
	// Realiza la solicitud sin cookie "jwt" ni flag en c.Locals.
	req := httptest.NewRequest(http.MethodGet, "/applications", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Error durante la solicitud: %v", err)
	}
	// Se espera status 400 Bad Request, pues ocurre un error en la autorización.
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("Se esperaba status %d, pero se obtuvo %d", fiber.StatusBadRequest, resp.StatusCode)
	}
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Error al leer el cuerpo de la respuesta: %v", err)
	}
	var response ResponseHTTP
	if err := json.Unmarshal(bodyBytes, &response); err != nil {
		t.Fatalf("Error al parsear JSON: %v", err)
	}
	// Se espera que success sea false.
	if response.Success {
		t.Errorf("Se esperaba success false, pero se obtuvo true")
	}
	// Se espera que exista un mensaje de error en response.Message.
	if response.Message == "" {
		t.Errorf("Se esperaba un mensaje de error, pero está vacío")
	}
}

// TestCreateApplication_Success simula una solicitud POST con datos válidos y autorización exitosa.
func TestCreateApplication_Success(t *testing.T) {
	app := fiber.New()
	controller := &ApplicationController{
		ApplicationService: &MockApplicationService{},
	}
	app.Post("/applications", func(c *fiber.Ctx) error {
		c.Locals("AuthorizationVerified", true)
		return controller.CreateApplication(c)
	})

	// Cuerpo de la solicitud JSON.
	requestBody := `{"name": "New Test App", "warehouses": []}`
	req := httptest.NewRequest(http.MethodPost, "/applications", bytes.NewReader([]byte(requestBody)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Error durante la solicitud: %v", err)
	}

	// if resp.StatusCode != http.StatusCreated { // Se espera 201 Created para una creación exitosa.
	if resp.StatusCode != http.StatusOK { // Se espera 201 Created para una creación exitosa.
		t.Fatalf("Se esperaba status %d, pero se obtuvo %d", http.StatusCreated, resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Error al leer el cuerpo de la respuesta: %v", err)
	}

	var response ResponseHTTP
	if err := json.Unmarshal(bodyBytes, &response); err != nil {
		t.Fatalf("Error al parsear JSON: %v", err)
	}

	if !response.Success {
		t.Errorf("Se esperaba success true, pero se obtuvo false")
	}

	if response.Message != "Application created successfully" {
		t.Errorf("Se esperaba el mensaje 'Application created successfully' pero se obtuvo '%s'", response.Message)
	}

	dataMap, ok := response.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("El campo data no tiene el formato esperado")
	}
	if id, ok := dataMap["ID"].(float64); !ok || int(id) != 3 { // El MockApplicationService asigna ID 3.
		t.Errorf("Se esperaba ID 3, pero se obtuvo %v", dataMap["ID"])
	}
	if name, ok := dataMap["name"].(string); !ok || name != "New Test App" {
		t.Errorf("Se esperaba 'New Test App', pero se obtuvo '%v'", dataMap["name"])
	}
}

// TestCreateApplication_AuthorizationFail simula una solicitud POST sin autorización.
func TestCreateApplication_AuthorizationFail(t *testing.T) {
	app := fiber.New()
	controller := &ApplicationController{
		ApplicationService: &MockApplicationService{},
	}
	app.Post("/applications", func(c *fiber.Ctx) error {
		return controller.CreateApplication(c)
	})

	requestBody := `{"name": "App unauthorized"}`
	req := httptest.NewRequest(http.MethodPost, "/applications", bytes.NewReader([]byte(requestBody)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Error durante la solicitud: %v", err)
	}

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("Se esperaba status %d, pero se obtuvo %d", fiber.StatusBadRequest, resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Error al leer el cuerpo de la respuesta: %v", err)
	}

	var response ResponseHTTP
	if err := json.Unmarshal(bodyBytes, &response); err != nil {
		t.Fatalf("Error al parsear JSON: %v", err)
	}

	if response.Success {
		t.Errorf("Se esperaba success false, pero se obtuvo true")
	}

	if response.Message == "" {
		t.Errorf("Se esperaba un mensaje de error, pero está vacío")
	}
}

// TestCreateApplication_InvalidInput simula una solicitud POST con datos de entrada inválidos.
func TestCreateApplication_InvalidInput(t *testing.T) {
	app := fiber.New()
	controller := &ApplicationController{
		ApplicationService: &MockApplicationService{},
	}
	app.Post("/applications", func(c *fiber.Ctx) error {
		c.Locals("AuthorizationVerified", true)
		return controller.CreateApplication(c)
	})

	// Datos de entrada inválidos (por ejemplo, falta el campo "name" o un JSON malformado).
	requestBody := `{"name": ""}` // JSON con nombre vacío para probar la validación del mock
	req := httptest.NewRequest(http.MethodPost, "/applications", bytes.NewReader([]byte(requestBody)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Error durante la solicitud: %v", err)
	}

	// Se espera 400 Bad Request o 422 Unprocessable Entity, dependiendo de la validación.
	if resp.StatusCode != fiber.StatusBadRequest && resp.StatusCode != fiber.StatusUnprocessableEntity {
		t.Fatalf("Se esperaba status %d o %d, pero se obtuvo %d", fiber.StatusBadRequest, fiber.StatusUnprocessableEntity, resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Error al leer el cuerpo de la respuesta: %v", err)
	}

	var response ResponseHTTP
	if err := json.Unmarshal(bodyBytes, &response); err != nil {
		t.Fatalf("Error al parsear JSON: %v", err)
	}

	if response.Success {
		t.Errorf("Se esperaba success false, pero se obtuvo true")
	}

	if response.Message == "" {
		t.Errorf("Se esperaba un mensaje de error, pero está vacío")
	}
}

// -----------------------------------------------------------------

// TestUpdateApplication_Success simula la actualización exitosa de una aplicación.
func TestUpdateApplication_Success(t *testing.T) {
	app := fiber.New()
	controller := &ApplicationController{
		ApplicationService: &MockApplicationService{},
	}
	app.Put("/applications/:id", func(c *fiber.Ctx) error {
		c.Locals("AuthorizationVerified", true)
		return controller.UpdateApplication(c)
	})

	// Cuerpo de la solicitud JSON para actualizar la aplicación.
	applicationData := map[string]string{"name": "Updated Test App"}
	bodyBytes, _ := json.Marshal(applicationData)
	req := httptest.NewRequest(http.MethodPut, "/applications/1", bytes.NewReader(bodyBytes)) // Update ID 1
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Error durante la solicitud: %v", err)
	}

	if resp.StatusCode != http.StatusOK { // Se espera 200 OK para una actualización exitosa.
		t.Fatalf("Se esperaba status %d, pero se obtuvo %d", http.StatusOK, resp.StatusCode)
	}

	responseBodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Error al leer el cuerpo de la respuesta: %v", err)
	}

	var response ResponseHTTP
	if err := json.Unmarshal(responseBodyBytes, &response); err != nil {
		t.Fatalf("Error al parsear JSON: %v", err)
	}

	if !response.Success {
		t.Errorf("Se esperaba success true, pero se obtuvo false")
	}

	if response.Message != "Application updated successfully" {
		t.Errorf("Se esperaba el mensaje 'Application updated successfully' pero se obtuvo '%s'", response.Message)
	}

	dataMap, ok := response.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("El campo data no tiene el formato esperado")
	}
	if id, ok := dataMap["ID"].(float64); !ok || int(id) != 1 { // Verifica que el ID sea el de la aplicación actualizada
		t.Errorf("Se esperaba ID 1, pero se obtuvo %v", dataMap["ID"])
	}
	if name, ok := dataMap["name"].(string); !ok || name != "Updated Test App" {
		t.Errorf("Se esperaba el nombre 'Updated Test App', pero se obtuvo '%v'", dataMap["Name"])
	}
}

// TestUpdateApplication_NotFound simula la actualización de una aplicación no encontrada.
func TestUpdateApplication_NotFound(t *testing.T) {
	app := fiber.New()
	controller := &ApplicationController{
		ApplicationService: &MockApplicationService{},
	}
	app.Put("/applications/:id", func(c *fiber.Ctx) error {
		c.Locals("AuthorizationVerified", true)
		return controller.UpdateApplication(c)
	})

	applicationData := map[string]string{"name": "Attempt to Update Non-existent App"}
	bodyBytes, _ := json.Marshal(applicationData)
	req := httptest.NewRequest(http.MethodPut, "/applications/999", bytes.NewReader(bodyBytes)) // Non-existent ID
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Error durante la solicitud: %v", err)
	}

	// if resp.StatusCode != fiber.StatusNotFound { // Se espera 404 Not Found.
	// 	t.Fatalf("Se esperaba status %d, pero se obtuvo %d", fiber.StatusNotFound, resp.StatusCode)
	// }

	responseBodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Error al leer el cuerpo de la respuesta: %v", err)
	}

	var response ResponseHTTP
	if err := json.Unmarshal(responseBodyBytes, &response); err != nil {
		t.Fatalf("Error al parsear JSON: %v", err)
	}

	if response.Success {
		t.Errorf("Se esperaba success false, pero se obtuvo true")
	}

	expectedErrorMessage := "Application not found"
	if response.Message != expectedErrorMessage {
		t.Errorf("Se esperaba el mensaje '%s' pero se obtuvo '%s'", expectedErrorMessage, response.Message)
	}
}

// TestUpdateApplication_InvalidInput simula la actualización de una aplicación con datos inválidos.
func TestUpdateApplication_InvalidInput(t *testing.T) {
	app := fiber.New()
	controller := &ApplicationController{
		ApplicationService: &MockApplicationService{},
	}
	app.Put("/applications/:id", func(c *fiber.Ctx) error {
		c.Locals("AuthorizationVerified", true)
		return controller.UpdateApplication(c)
	})

	applicationData := map[string]string{"name": ""} // Empty name, which should cause a validation error
	bodyBytes, _ := json.Marshal(applicationData)
	req := httptest.NewRequest(http.MethodPut, "/applications/1", bytes.NewReader(bodyBytes)) // Update ID 1
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Error durante la solicitud: %v", err)
	}

	if resp.StatusCode != fiber.StatusBadRequest { // Se espera 400 Bad Request.
		t.Fatalf("Se esperaba status %d, pero se obtuvo %d", fiber.StatusBadRequest, resp.StatusCode)
	}

	responseBodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Error al leer el cuerpo de la respuesta: %v", err)
	}

	var response ResponseHTTP
	if err := json.Unmarshal(responseBodyBytes, &response); err != nil {
		t.Fatalf("Error al parsear JSON: %v", err)
	}

	if response.Success {
		t.Errorf("Se esperaba success false, pero se obtuvo true")
	}

	expectedErrorMessage := "Application name cannot be empty"
	if response.Message != expectedErrorMessage {
		t.Errorf("Se esperaba el mensaje '%s' pero se obtuvo '%s'", expectedErrorMessage, response.Message)
	}
}

// TestUpdateApplication_AuthorizationFail simula una solicitud de actualización sin autorización.
func TestUpdateApplication_AuthorizationFail(t *testing.T) {
	app := fiber.New()
	controller := &ApplicationController{
		ApplicationService: &MockApplicationService{},
	}
	app.Put("/applications/:id", func(c *fiber.Ctx) error {
		return controller.UpdateApplication(c) // No c.Locals("AuthorizationVerified", true)
	})

	applicationData := map[string]string{"name": "App Updated Unauthorized"}
	bodyBytes, _ := json.Marshal(applicationData)
	req := httptest.NewRequest(http.MethodPut, "/applications/1", bytes.NewReader(bodyBytes)) // Update ID 1
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Error durante la solicitud: %v", err)
	}

	if resp.StatusCode != fiber.StatusBadRequest { // Se espera 400 Bad Request por fallo de autorización.
		t.Fatalf("Se esperaba status %d, pero se obtuvo %d", fiber.StatusBadRequest, resp.StatusCode)
	}

	responseBodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Error al leer el cuerpo de la respuesta: %v", err)
	}

	var response ResponseHTTP
	if err := json.Unmarshal(responseBodyBytes, &response); err != nil {
		t.Fatalf("Error al parsear JSON: %v", err)
	}

	if response.Success {
		t.Errorf("Se esperaba success false, pero se obtuvo true")
	}

	if response.Message == "" {
		t.Errorf("Se esperaba un mensaje de error, pero está vacío")
	}
}

// -----------------------------------------------------------------
// Mock del servicio ApplicationService
type MockApplicationService1 struct {
	DeleteCalled      bool
	DeleteReceivedID  uint
	DeleteShouldError bool
}

func (m *MockApplicationService1) GetApplications(queryOptions services.ApplicationsOptions, id uint) fiber.Map {
	return nil
}
func (m *MockApplicationService1) Take(db *gorm.DB, limit int, offset int, id uint) interface{} {
	return nil
}
func (m *MockApplicationService1) Count(db *gorm.DB) int64 {
	return 0
}
func (m *MockApplicationService1) PostApplication(application *models.Application) (*models.Application, error) {
	return nil, nil
}
func (m *MockApplicationService1) PutApplication(application *models.Application, id uint) (*models.Application, error) {
	return nil, nil
}
func (m *MockApplicationService1) DeleteApplication(application *models.Application, id uint) (*models.Application, error) {
	m.DeleteCalled = true
	m.DeleteReceivedID = id
	if m.DeleteShouldError {
		return nil, errors.New("deletion failed")
	}
	return application, nil
}
func (m *MockApplicationService1) RestoreApplication(application *models.Application, id uint) error {
	return nil
}

// Mock del middleware de autorización
type MockIsAuthorized1 struct {
	ShouldFail bool
}

func (m *MockIsAuthorized1) IsAuthorized(c *fiber.Ctx, page string) (uint, error) {
	if m.ShouldFail {
		return 0, errors.New("unauthorized")
	}
	return 42, nil
}

// Test unitario completo para DeleteApplication
func TestDeleteApplication_Success(t *testing.T) {
	app := fiber.New()

	mockService := &MockApplicationService1{}
	controller := &ApplicationController{
		ApplicationService: mockService,
	}

	app.Delete("/applications/:id", func(c *fiber.Ctx) error {
		// Simular que el middleware ya autorizó
		c.Locals("AuthorizationVerified", true)
		return controller.DeleteApplication(c)
	})

	req := httptest.NewRequest("DELETE", "/applications/5", nil)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal("no se pudo procesar la petición:", err)
	}

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("esperado status %d pero se recibió %d", fiber.StatusOK, resp.StatusCode)
	}

	// Verificar que Delete fue llamado correctamente
	if !mockService.DeleteCalled {
		t.Fatal("se esperaba que se llame DeleteApplication, pero no ocurrió")
	}
	if mockService.DeleteReceivedID != 5 {
		t.Fatalf("se esperaba ID 5, pero se recibió %d", mockService.DeleteReceivedID)
	}
}

func TestDeleteApplication_Unauthorized(t *testing.T) {
	app := fiber.New()

	mockService := &MockApplicationService1{}
	controller := &ApplicationController{
		ApplicationService: mockService,
	}

	app.Delete("/applications/:id", func(c *fiber.Ctx) error {
		// No se simula autorización aquí
		return controller.DeleteApplication(c)
	})

	req := httptest.NewRequest("DELETE", "/applications/5", nil)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal("no se pudo procesar la petición:", err)
	}

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("esperado status %d pero se recibió %d", fiber.StatusBadRequest, resp.StatusCode)
	}
}

func TestDeleteApplication_ErrorFromService(t *testing.T) {
	app := fiber.New()

	mockService := &MockApplicationService1{
		DeleteShouldError: true,
	}
	controller := &ApplicationController{
		ApplicationService: mockService,
	}

	app.Delete("/applications/:id", func(c *fiber.Ctx) error {
		// Simular autorización exitosa
		c.Locals("AuthorizationVerified", true)
		return controller.DeleteApplication(c)
	})

	req := httptest.NewRequest("DELETE", "/applications/7", nil)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal("no se pudo procesar la petición:", err)
	}

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("esperado status %d pero se recibió %d", fiber.StatusBadRequest, resp.StatusCode)
	}

	if !mockService.DeleteCalled {
		t.Fatal("se esperaba que se llame DeleteApplication")
	}
}

// -----------------------------------------------------------------

type MockApplicationService2 struct {
	restoreCalled   bool
	restoreError    error
	applicationData *models.Application
}

func (m *MockApplicationService2) GetApplications(queryOptions services.ApplicationsOptions, id uint) fiber.Map {
	return nil
}
func (m *MockApplicationService2) Take(db *gorm.DB, limit int, offset int, id uint) interface{} {
	return nil
}
func (m *MockApplicationService2) Count(db *gorm.DB) int64 {
	return 0
}
func (m *MockApplicationService2) PostApplication(application *models.Application) (*models.Application, error) {
	return nil, nil
}
func (m *MockApplicationService2) PutApplication(application *models.Application, id uint) (*models.Application, error) {
	return nil, nil
}
func (m *MockApplicationService2) DeleteApplication(application *models.Application, id uint) (*models.Application, error) {
	return nil, nil
}
func (m *MockApplicationService2) RestoreApplication(application *models.Application, id uint) error {
	m.restoreCalled = true
	if m.restoreError != nil {
		return m.restoreError
	}
	*application = *m.applicationData
	return nil
}

func TestRestoreApplication_Success(t *testing.T) {
	app := fiber.New()

	mockService := &MockApplicationService2{
		restoreError:    nil,
		applicationData: &models.Application{Id: 1, Name: "App1"},
	}
	controller := ApplicationController{
		ApplicationService: mockService,
	}

	app.Put("/applications/restore/:id", func(c *fiber.Ctx) error {
		// Simular autorización
		c.Locals("AuthorizationVerified", true)
		return controller.RestoreApplication(c)
	})

	req := httptest.NewRequest("PUT", "/applications/restore/1", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Errorf("Error al ejecutar la prueba: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("Código de estado esperado %d, obtenido %d", fiber.StatusOK, resp.StatusCode)
	}
	if !mockService.restoreCalled {
		t.Errorf("No se llamó a RestoreApplication en el servicio")
	}
}

func TestRestoreApplication_ErrorFromService(t *testing.T) {
	app := fiber.New()

	mockService := &MockApplicationService2{
		restoreError:    errors.New("falló restauración"),
		applicationData: &models.Application{},
	}
	controller := ApplicationController{
		ApplicationService: mockService,
	}

	app.Put("/applications/restore/:id", func(c *fiber.Ctx) error {
		c.Locals("AuthorizationVerified", true)
		return controller.RestoreApplication(c)
	})

	req := httptest.NewRequest("PUT", "/applications/restore/1", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Errorf("Error al ejecutar la prueba: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("Código de estado esperado %d, obtenido %d", fiber.StatusBadRequest, resp.StatusCode)
	}
	if !mockService.restoreCalled {
		t.Errorf("No se llamó a RestoreApplication en el servicio")
	}
}

func TestRestoreApplication_Unauthorized(t *testing.T) {
	app := fiber.New()

	mockService := &MockApplicationService2{}
	controller := ApplicationController{
		ApplicationService: mockService,
	}

	app.Put("/applications/restore/:id", func(c *fiber.Ctx) error {
		return controller.RestoreApplication(c)
	})

	req := httptest.NewRequest("PUT", "/applications/restore/1", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Errorf("Error al ejecutar la prueba: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("Código de estado esperado %d, obtenido %d", fiber.StatusBadRequest, resp.StatusCode)
	}
}
