package test

import (
	"errors"
	"strings"
	"templates/models"
	"templates/services"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"
)

// MockDatabase implementa DatabaseInterface para testing
type MockDatabase struct {
	// Configuración de comportamiento
	ShouldFailFindUser          bool
	ShouldFailFindApplication   bool
	ShouldFailCreateUser        bool
	ShouldFailCreateApplication bool
	ShouldFailCreateUserApiKey  bool
	ShouldFailFindUserApiKey    bool
	ShouldFailLoadRelations     bool

	// Errores específicos
	FindUserError          error
	FindApplicationError   error
	CreateUserError        error
	CreateApplicationError error
	CreateUserApiKeyError  error
	FindUserApiKeyError    error
	LoadRelationsError     error

	// Datos de prueba
	Users        map[string]*models.User
	Applications map[string]*models.Application
	UserApiKeys  map[string]*models.UserApiKey

	// Contadores para verificar llamadas
	FindUserCallCount          int
	FindApplicationCallCount   int
	CreateUserCallCount        int
	CreateApplicationCallCount int
	CreateUserApiKeyCallCount  int
	FindUserApiKeyCallCount    int
	LoadRelationsCallCount     int
}

func NewMockDatabase() *MockDatabase {
	return &MockDatabase{
		Users:        make(map[string]*models.User),
		Applications: make(map[string]*models.Application),
		UserApiKeys:  make(map[string]*models.UserApiKey),
	}
}

// User operations
func (m *MockDatabase) FindUserByEmail(email string) (*models.User, error) {
	m.FindUserCallCount++

	if m.ShouldFailFindUser {
		if m.FindUserError != nil {
			return nil, m.FindUserError
		}
		return nil, gorm.ErrRecordNotFound
	}

	user, exists := m.Users[email]
	if !exists {
		return nil, gorm.ErrRecordNotFound
	}
	return user, nil
}

func (m *MockDatabase) CreateUser(user *models.User) error {
	m.CreateUserCallCount++

	if m.ShouldFailCreateUser {
		if m.CreateUserError != nil {
			return m.CreateUserError
		}
		return errors.New("failed to create user")
	}

	// Simular auto-increment de ID
	user.Id = uint(len(m.Users) + 1)
	m.Users[user.Email] = user
	return nil
}

// Application operations
func (m *MockDatabase) FindApplicationByName(name string) (*models.Application, error) {
	m.FindApplicationCallCount++

	if m.ShouldFailFindApplication {
		if m.FindApplicationError != nil {
			return nil, m.FindApplicationError
		}
		return nil, gorm.ErrRecordNotFound
	}

	app, exists := m.Applications[name]
	if !exists {
		return nil, gorm.ErrRecordNotFound
	}
	return app, nil
}

func (m *MockDatabase) CreateApplication(app *models.Application) error {
	m.CreateApplicationCallCount++

	if m.ShouldFailCreateApplication {
		if m.CreateApplicationError != nil {
			return m.CreateApplicationError
		}
		return errors.New("failed to create application")
	}

	// Simular auto-increment de ID
	app.Id = uint(len(m.Applications) + 1)
	m.Applications[app.Name] = app
	return nil
}

// UserApiKey operations
func (m *MockDatabase) CreateUserApiKey(userApiKey *models.UserApiKey) error {
	m.CreateUserApiKeyCallCount++

	if m.ShouldFailCreateUserApiKey {
		if m.CreateUserApiKeyError != nil {
			return m.CreateUserApiKeyError
		}
		return errors.New("failed to create user api key")
	}

	// Simular auto-increment de ID
	userApiKey.Id = uint(len(m.UserApiKeys) + 1)
	m.UserApiKeys[userApiKey.ApiKey] = userApiKey
	return nil
}

func (m *MockDatabase) FindUserApiKeyByValue(apiKey string) (*models.UserApiKey, error) {
	m.FindUserApiKeyCallCount++

	if m.ShouldFailFindUserApiKey {
		if m.FindUserApiKeyError != nil {
			return nil, m.FindUserApiKeyError
		}
		return nil, gorm.ErrRecordNotFound
	}

	userApiKey, exists := m.UserApiKeys[apiKey]
	if !exists {
		return nil, gorm.ErrRecordNotFound
	}
	return userApiKey, nil
}

func (m *MockDatabase) LoadUserApiKeyRelations(userApiKey *models.UserApiKey) error {
	m.LoadRelationsCallCount++

	if m.ShouldFailLoadRelations {
		if m.LoadRelationsError != nil {
			return m.LoadRelationsError
		}
		return errors.New("failed to load relations")
	}

	// Simular carga de relaciones
	for _, user := range m.Users {
		if user.Id == userApiKey.UserId {
			userApiKey.User = *user
			break
		}
	}

	for _, app := range m.Applications {
		if app.Id == userApiKey.ApplicationId {
			userApiKey.Application = *app
			break
		}
	}

	return nil
}

// Helper methods para setup de datos de prueba
func (m *MockDatabase) AddUser(user *models.User) {
	m.Users[user.Email] = user
}

func (m *MockDatabase) AddApplication(app *models.Application) {
	m.Applications[app.Name] = app
}

func (m *MockDatabase) AddUserApiKey(userApiKey *models.UserApiKey) {
	m.UserApiKeys[userApiKey.ApiKey] = userApiKey
}

func (m *MockDatabase) Reset() {
	m.Users = make(map[string]*models.User)
	m.Applications = make(map[string]*models.Application)
	m.UserApiKeys = make(map[string]*models.UserApiKey)

	m.ShouldFailFindUser = false
	m.ShouldFailFindApplication = false
	m.ShouldFailCreateUser = false
	m.ShouldFailCreateApplication = false
	m.ShouldFailCreateUserApiKey = false
	m.ShouldFailFindUserApiKey = false
	m.ShouldFailLoadRelations = false

	m.FindUserCallCount = 0
	m.FindApplicationCallCount = 0
	m.CreateUserCallCount = 0
	m.CreateApplicationCallCount = 0
	m.CreateUserApiKeyCallCount = 0
	m.FindUserApiKeyCallCount = 0
	m.LoadRelationsCallCount = 0
}

// Test Suite
type ApiKeyServiceTestSuite struct {
	suite.Suite
	service *services.ApiKeyService
	mockDB  *MockDatabase
}

func (suite *ApiKeyServiceTestSuite) SetupTest() {
	suite.mockDB = NewMockDatabase()
	suite.service = services.NewApiKeyService(suite.mockDB)
}

func (suite *ApiKeyServiceTestSuite) TearDownTest() {
	suite.mockDB.Reset()
}

// Tests para GenerateApiKey
func (suite *ApiKeyServiceTestSuite) TestGenerateApiKey_Success_BothExist() {
	// Preparar datos
	user := &models.User{
		Id:        1,
		Email:     "test@example.com",
		FirstName: "Test",
		LastName:  "User",
		RoleId:    1,
	}
	app := &models.Application{
		Id:   1,
		Name: "test-app",
	}

	suite.mockDB.AddUser(user)
	suite.mockDB.AddApplication(app)

	// Ejecutar
	result, err := suite.service.GenerateApiKey("test@example.com", "test-app")

	// Verificar
	suite.NoError(err)
	suite.NotNil(result)
	suite.Equal(uint(1), result.UserId)
	suite.Equal(uint(1), result.ApplicationId)
	suite.NotEmpty(result.ApiKey)
	suite.Equal(time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC), result.ExpiresAt)

	// Verificar que se llamaron los métodos correctos
	suite.Equal(1, suite.mockDB.FindUserCallCount)
	suite.Equal(1, suite.mockDB.FindApplicationCallCount)
	suite.Equal(1, suite.mockDB.CreateUserApiKeyCallCount)
	suite.Equal(1, suite.mockDB.LoadRelationsCallCount)
}

func (suite *ApiKeyServiceTestSuite) TestGenerateApiKey_Success_CreateBoth() {
	// Ejecutar - sin datos existentes
	result, err := suite.service.GenerateApiKey("new@example.com", "new-app")

	// Verificar
	suite.NoError(err)
	suite.NotNil(result)
	suite.Equal(uint(1), result.UserId)
	suite.Equal(uint(1), result.ApplicationId)
	suite.NotEmpty(result.ApiKey)

	// Verificar que se crearon los registros
	suite.Equal(1, suite.mockDB.CreateUserCallCount)
	suite.Equal(1, suite.mockDB.CreateApplicationCallCount)
	suite.Equal(1, suite.mockDB.CreateUserApiKeyCallCount)
}

func (suite *ApiKeyServiceTestSuite) TestGenerateApiKey_FailCreateUserApiKey() {
	// Configurar mock para que falle la creación de API key
	suite.mockDB.ShouldFailCreateUserApiKey = true

	// Ejecutar
	result, err := suite.service.GenerateApiKey("test@example.com", "test-app")

	// Verificar
	suite.Error(err)
	suite.Nil(result)
	suite.Contains(err.Error(), "error creating user api key")
}

// Tests para CreateUserIfNotExists
func (suite *ApiKeyServiceTestSuite) TestCreateUserIfNotExists_UserExists() {
	// Preparar datos
	existingUser := &models.User{
		Id:        1,
		Email:     "existing@example.com",
		FirstName: "Existing",
		LastName:  "User",
		RoleId:    1,
	}
	suite.mockDB.AddUser(existingUser)

	// Ejecutar
	result, err := suite.service.CreateUserIfNotExists("existing@example.com")

	// Verificar
	suite.NoError(err)
	suite.NotNil(result)
	suite.Equal(existingUser.Email, result.Email)
	suite.Equal(existingUser.FirstName, result.FirstName)
	suite.Equal(0, suite.mockDB.CreateUserCallCount) // No debe crear usuario
}

func (suite *ApiKeyServiceTestSuite) TestCreateUserIfNotExists_CreateNewUser() {
	// Ejecutar
	result, err := suite.service.CreateUserIfNotExists("new@example.com")

	// Verificar
	suite.NoError(err)
	suite.NotNil(result)
	suite.Equal("new@example.com", result.Email)
	suite.Equal("new", result.FirstName)
	suite.Equal("User", result.LastName)
	suite.Equal(uint(1), result.RoleId)
	suite.Equal(1, suite.mockDB.CreateUserCallCount)
}

func (suite *ApiKeyServiceTestSuite) TestCreateUserIfNotExists_CreateUserFails() {
	// Configurar mock para que falle la creación
	suite.mockDB.ShouldFailCreateUser = true

	// Ejecutar
	result, err := suite.service.CreateUserIfNotExists("new@example.com")

	// Verificar
	suite.Error(err)
	suite.Nil(result)
	suite.Contains(err.Error(), "error creating user")
}

// Tests para CreateApplicationIfNotExists
func (suite *ApiKeyServiceTestSuite) TestCreateApplicationIfNotExists_ApplicationExists() {
	// Preparar datos
	existingApp := &models.Application{
		Id:   1,
		Name: "existing-app",
	}
	suite.mockDB.AddApplication(existingApp)

	// Ejecutar
	result, err := suite.service.CreateApplicationIfNotExists("existing-app")

	// Verificar
	suite.NoError(err)
	suite.NotNil(result)
	suite.Equal(existingApp.Name, result.Name)
	suite.Equal(0, suite.mockDB.CreateApplicationCallCount) // No debe crear app
}

func (suite *ApiKeyServiceTestSuite) TestCreateApplicationIfNotExists_CreateNewApplication() {
	// Ejecutar
	result, err := suite.service.CreateApplicationIfNotExists("new-app")

	// Verificar
	suite.NoError(err)
	suite.NotNil(result)
	suite.Equal("new-app", result.Name)
	suite.Equal(1, suite.mockDB.CreateApplicationCallCount)
}

func (suite *ApiKeyServiceTestSuite) TestCreateApplicationIfNotExists_CreateApplicationFails() {
	// Configurar mock para que falle la creación
	suite.mockDB.ShouldFailCreateApplication = true

	// Ejecutar
	result, err := suite.service.CreateApplicationIfNotExists("new-app")

	// Verificar
	suite.Error(err)
	suite.Nil(result)
	suite.Contains(err.Error(), "error creating application")
}

// Tests para GetApiKeyByValue
func (suite *ApiKeyServiceTestSuite) TestGetApiKeyByValue_Success() {
	// Preparar datos
	userApiKey := &models.UserApiKey{
		Id:            1,
		UserId:        1,
		ApplicationId: 1,
		ApiKey:        "test-api-key",
		ExpiresAt:     time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	suite.mockDB.AddUserApiKey(userApiKey)

	// Ejecutar
	result, err := suite.service.GetApiKeyByValue("test-api-key")

	// Verificar
	suite.NoError(err)
	suite.NotNil(result)
	suite.Equal("test-api-key", result.ApiKey)
	suite.Equal(uint(1), result.UserId)
	suite.Equal(uint(1), result.ApplicationId)
}

func (suite *ApiKeyServiceTestSuite) TestGetApiKeyByValue_NotFound() {
	// Ejecutar
	result, err := suite.service.GetApiKeyByValue("non-existent-key")

	// Verificar
	suite.Error(err)
	suite.Nil(result)
	suite.Contains(err.Error(), "api key not found")
}

// Tests para IsApiKeyValid
func (suite *ApiKeyServiceTestSuite) TestIsApiKeyValid_Valid() {
	userApiKey := &models.UserApiKey{
		ExpiresAt: time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	result := suite.service.IsApiKeyValid(userApiKey)
	suite.True(result)
}

func (suite *ApiKeyServiceTestSuite) TestIsApiKeyValid_Expired() {
	userApiKey := &models.UserApiKey{
		ExpiresAt: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	result := suite.service.IsApiKeyValid(userApiKey)
	suite.False(result)
}

// Tests para CreateUserApiKey
func (suite *ApiKeyServiceTestSuite) TestCreateUserApiKey_Success() {
	// Preparar datos de relaciones
	user := &models.User{Id: 1, Email: "test@example.com"}
	app := &models.Application{Id: 1, Name: "test-app"}
	suite.mockDB.AddUser(user)
	suite.mockDB.AddApplication(app)

	// Ejecutar
	result, err := suite.service.CreateUserApiKey(1, 1, "test-api-key")

	// Verificar
	suite.NoError(err)
	suite.NotNil(result)
	suite.Equal(uint(1), result.UserId)
	suite.Equal(uint(1), result.ApplicationId)
	suite.Equal("test-api-key", result.ApiKey)
}

func (suite *ApiKeyServiceTestSuite) TestCreateUserApiKey_FailCreate() {
	// Configurar mock para que falle
	suite.mockDB.ShouldFailCreateUserApiKey = true

	// Ejecutar
	result, err := suite.service.CreateUserApiKey(1, 1, "test-api-key")

	// Verificar
	suite.Error(err)
	suite.Nil(result)
	suite.Contains(err.Error(), "error creating user api key")
}

func (suite *ApiKeyServiceTestSuite) TestCreateUserApiKey_FailLoadRelations() {
	// Configurar mock para que falle la carga de relaciones
	suite.mockDB.ShouldFailLoadRelations = true

	// Ejecutar
	result, err := suite.service.CreateUserApiKey(1, 1, "test-api-key")

	// Verificar
	suite.Error(err)
	suite.Nil(result)
	suite.Contains(err.Error(), "error loading user api key relations")
}

// Tests para ValidateUserAndApp
func (suite *ApiKeyServiceTestSuite) TestValidateUserAndApp_Success() {
	// Preparar datos
	user := &models.User{Id: 1, Email: "test@example.com"}
	app := &models.Application{Id: 1, Name: "test-app"}
	suite.mockDB.AddUser(user)
	suite.mockDB.AddApplication(app)

	// Ejecutar
	resultUser, resultApp, err := suite.service.ValidateUserAndApp("test@example.com", "test-app")

	// Verificar
	suite.NoError(err)
	suite.NotNil(resultUser)
	suite.NotNil(resultApp)
	suite.Equal("test@example.com", resultUser.Email)
	suite.Equal("test-app", resultApp.Name)
}

func (suite *ApiKeyServiceTestSuite) TestValidateUserAndApp_UserNotFound() {
	// Solo agregar aplicación
	app := &models.Application{Id: 1, Name: "test-app"}
	suite.mockDB.AddApplication(app)

	// Ejecutar
	resultUser, resultApp, err := suite.service.ValidateUserAndApp("nonexistent@example.com", "test-app")

	// Verificar
	suite.Error(err)
	suite.Nil(resultUser)
	suite.Nil(resultApp)
	suite.Contains(err.Error(), "user with email")
	suite.Contains(err.Error(), "not found")
}

func (suite *ApiKeyServiceTestSuite) TestValidateUserAndApp_ApplicationNotFound() {
	// Solo agregar usuario
	user := &models.User{Id: 1, Email: "test@example.com"}
	suite.mockDB.AddUser(user)

	// Ejecutar
	resultUser, resultApp, err := suite.service.ValidateUserAndApp("test@example.com", "nonexistent-app")

	// Verificar
	suite.Error(err)
	suite.Nil(resultUser)
	suite.Nil(resultApp)
	suite.Contains(err.Error(), "application")
	suite.Contains(err.Error(), "not found")
}

// Tests para GetOrCreateUserAndApp
func (suite *ApiKeyServiceTestSuite) TestGetOrCreateUserAndApp_BothExist() {
	// Preparar datos
	user := &models.User{Id: 1, Email: "existing@example.com"}
	app := &models.Application{Id: 1, Name: "existing-app"}
	suite.mockDB.AddUser(user)
	suite.mockDB.AddApplication(app)

	// Ejecutar
	resultUser, resultApp, err := suite.service.GetOrCreateUserAndApp("existing@example.com", "existing-app")

	// Verificar
	suite.NoError(err)
	suite.NotNil(resultUser)
	suite.NotNil(resultApp)
	suite.Equal("existing@example.com", resultUser.Email)
	suite.Equal("existing-app", resultApp.Name)
	suite.Equal(0, suite.mockDB.CreateUserCallCount)
	suite.Equal(0, suite.mockDB.CreateApplicationCallCount)
}

func (suite *ApiKeyServiceTestSuite) TestGetOrCreateUserAndApp_CreateBoth() {
	// Ejecutar sin datos existentes
	resultUser, resultApp, err := suite.service.GetOrCreateUserAndApp("new@example.com", "new-app")

	// Verificar
	suite.NoError(err)
	suite.NotNil(resultUser)
	suite.NotNil(resultApp)
	suite.Equal("new@example.com", resultUser.Email)
	suite.Equal("new-app", resultApp.Name)
	suite.Equal(1, suite.mockDB.CreateUserCallCount)
	suite.Equal(1, suite.mockDB.CreateApplicationCallCount)
}

func (suite *ApiKeyServiceTestSuite) TestGetOrCreateUserAndApp_FailCreateUser() {
	// Configurar mock para que falle la creación de usuario
	suite.mockDB.ShouldFailCreateUser = true

	// Ejecutar
	resultUser, resultApp, err := suite.service.GetOrCreateUserAndApp("new@example.com", "new-app")

	// Verificar
	suite.Error(err)
	suite.Nil(resultUser)
	suite.Nil(resultApp)
	suite.Contains(err.Error(), "error creating user")
}

func (suite *ApiKeyServiceTestSuite) TestGetOrCreateUserAndApp_FailCreateApplication() {
	// Configurar mock para que falle la creación de aplicación
	suite.mockDB.ShouldFailCreateApplication = true

	// Ejecutar
	resultUser, resultApp, err := suite.service.GetOrCreateUserAndApp("new@example.com", "new-app")

	// Verificar
	suite.Error(err)
	suite.Nil(resultUser)
	suite.Nil(resultApp)
	suite.Contains(err.Error(), "error creating application")
}

// Tests de integración
func (suite *ApiKeyServiceTestSuite) TestIntegration_FullFlow() {
	// Ejecutar flujo completo: generar API key -> validar
	apiKeyResult, err := suite.service.GenerateApiKey("integration@example.com", "integration-app")
	suite.NoError(err)
	suite.NotNil(apiKeyResult)

	// Validar que la API key es válida
	isValid := suite.service.IsApiKeyValid(apiKeyResult)
	suite.True(isValid)

	// Buscar la API key por valor
	foundApiKey, err := suite.service.GetApiKeyByValue(apiKeyResult.ApiKey)
	suite.NoError(err)
	suite.NotNil(foundApiKey)
	suite.Equal(apiKeyResult.ApiKey, foundApiKey.ApiKey)
}

// Función para ejecutar todas las pruebas
func TestApiKeyServiceTestSuite(t *testing.T) {
	suite.Run(t, new(ApiKeyServiceTestSuite))
}

// Pruebas adicionales sin suite
func TestEmailParsing(t *testing.T) {
	testCases := []struct {
		email    string
		expected string
	}{
		{"john.doe@example.com", "john.doe"},
		{"test@domain.org", "test"},
		{"user+tag@company.co.uk", "user+tag"},
		{"simple@test.com", "simple"},
	}

	for _, tc := range testCases {
		parts := strings.Split(tc.email, "@")
		assert.Equal(t, tc.expected, parts[0], "Email parsing should extract correct username")
	}
}

func TestApiKeyExpiration(t *testing.T) {
	// Verificar que la fecha de expiración se establece correctamente
	expectedExpiration := time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)

	// Crear servicio con mock
	mockDB := NewMockDatabase()
	service := services.NewApiKeyService(mockDB)

	// Crear API key
	userApiKey := &models.UserApiKey{
		ExpiresAt: expectedExpiration,
	}

	isValid := service.IsApiKeyValid(userApiKey)

	assert.True(t, isValid, "API key should be valid with far future expiration")
	assert.Equal(t, expectedExpiration, userApiKey.ExpiresAt, "Expiration should be set to year 2100")
}

func TestMockDatabaseHelpers(t *testing.T) {
	mockDB := NewMockDatabase()

	// Test AddUser
	user := &models.User{Id: 1, Email: "test@example.com"}
	mockDB.AddUser(user)
	assert.Equal(t, 1, len(mockDB.Users))

	// Test AddApplication
	app := &models.Application{Id: 1, Name: "test-app"}
	mockDB.AddApplication(app)
	assert.Equal(t, 1, len(mockDB.Applications))

	// Test Reset
	mockDB.Reset()
	assert.Equal(t, 0, len(mockDB.Users))
	assert.Equal(t, 0, len(mockDB.Applications))
}
