package main

import (
	"fmt"
	"log"
	"templates/database"
	"templates/models"
	"templates/services"
)

// Ejemplo de uso del sistema de ApiKey refactorizado
func main() {
	fmt.Println("=== Ejemplo de Uso del Sistema ApiKey ===")

	// 1. Uso en producción con base de datos real
	fmt.Println("\n1. Uso en Producción:")
	productionExample()

	// 2. Uso en testing con mock
	fmt.Println("\n2. Uso en Testing:")
	testingExample()

	// 3. Ejemplo de mock personalizado
	fmt.Println("\n3. Mock Personalizado:")
	customMockExample()
}

// Ejemplo de uso en producción
func productionExample() {
	// Crear servicio con conexión real a base de datos
	service := services.NewApiKeyServiceWithGlobalDB()

	// Nota: En un entorno real, database.Connect() ya habría sido llamado
	fmt.Println("✅ Servicio creado con conexión real a BD")

	// Ejemplo de uso (sin ejecutar para evitar dependencias)
	fmt.Println("📝 Uso típico:")
	fmt.Println("   apiKey, err := service.GenerateApiKey(\"usuario@ejemplo.com\", \"mi-app\")")
	fmt.Println("   if err != nil { log.Fatal(err) }")
	fmt.Println("   fmt.Println(\"API Key generada:\", apiKey.ApiKey)")
}

// Ejemplo de uso en testing
func testingExample() {
	// Crear mock de base de datos
	mockDB := NewExampleMockDB()

	// Crear servicio con mock
	service := services.NewApiKeyService(mockDB)

	// Agregar datos de prueba
	user := &models.User{
		Id:        1,
		Email:     "test@example.com",
		FirstName: "Test",
		LastName:  "User",
		RoleId:    1,
	}
	mockDB.AddUser(user)

	app := &models.Application{
		Id:   1,
		Name: "test-app",
	}
	mockDB.AddApplication(app)

	// Generar API key
	apiKey, err := service.GenerateApiKey("test@example.com", "test-app")
	if err != nil {
		log.Printf("❌ Error generando API key: %v", err)
		return
	}

	fmt.Printf("✅ API Key generada: %s\n", apiKey.ApiKey)
	fmt.Printf("📅 Expira: %s\n", apiKey.ExpiresAt.Format("2006-01-02"))
	fmt.Printf("👤 Usuario: %s %s\n", apiKey.User.FirstName, apiKey.User.LastName)
	fmt.Printf("🔧 Aplicación: %s\n", apiKey.Application.Name)

	// Verificar que la API key es válida
	isValid := service.IsApiKeyValid(apiKey)
	fmt.Printf("✅ API Key válida: %v\n", isValid)

	// Mostrar estadísticas del mock
	fmt.Printf("📊 Estadísticas del mock:\n")
	fmt.Printf("   - Usuarios encontrados: %d\n", mockDB.FindUserCallCount)
	fmt.Printf("   - Aplicaciones encontradas: %d\n", mockDB.FindApplicationCallCount)
	fmt.Printf("   - API Keys creadas: %d\n", mockDB.CreateUserApiKeyCallCount)
}

// Ejemplo de mock personalizado con diferentes escenarios
func customMockExample() {
	// Crear mock con configuración personalizada
	mockDB := NewExampleMockDB()
	service := services.NewApiKeyService(mockDB)

	fmt.Println("🧪 Probando diferentes escenarios:")

	// Escenario 1: Usuario no existe, se crea automáticamente
	fmt.Println("\n   Escenario 1: Usuario nuevo")
	apiKey1, err := service.GenerateApiKey("nuevo@ejemplo.com", "nueva-app")
	if err != nil {
		log.Printf("❌ Error: %v", err)
	} else {
		fmt.Printf("✅ Usuario creado automáticamente: %s\n", apiKey1.User.Email)
		fmt.Printf("✅ App creada automáticamente: %s\n", apiKey1.Application.Name)
	}

	// Escenario 2: Simular fallo en creación de usuario
	fmt.Println("\n   Escenario 2: Fallo en creación de usuario")
	mockDB.ShouldFailCreateUser = true
	_, err = service.GenerateApiKey("fallo@ejemplo.com", "test-app")
	if err != nil {
		fmt.Printf("❌ Error esperado: %v\n", err)
	}

	// Escenario 3: Simular fallo en creación de aplicación
	fmt.Println("\n   Escenario 3: Fallo en creación de aplicación")
	mockDB.Reset() // Resetear configuración
	mockDB.ShouldFailCreateApplication = true
	_, err = service.GenerateApiKey("test@ejemplo.com", "fallo-app")
	if err != nil {
		fmt.Printf("❌ Error esperado: %v\n", err)
	}

	// Escenario 4: Validar API key inexistente
	fmt.Println("\n   Escenario 4: API key inexistente")
	mockDB.Reset()
	_, err = service.GetApiKeyByValue("api-key-inexistente")
	if err != nil {
		fmt.Printf("❌ Error esperado: %v\n", err)
	}
}

// Mock simple para ejemplos
type ExampleMockDB struct {
	Users        map[string]*models.User
	Applications map[string]*models.Application
	UserApiKeys  map[string]*models.UserApiKey

	// Configuración de comportamiento
	ShouldFailCreateUser        bool
	ShouldFailCreateApplication bool
	ShouldFailCreateUserApiKey  bool

	// Contadores
	FindUserCallCount          int
	FindApplicationCallCount   int
	CreateUserCallCount        int
	CreateApplicationCallCount int
	CreateUserApiKeyCallCount  int
}

func NewExampleMockDB() *ExampleMockDB {
	return &ExampleMockDB{
		Users:        make(map[string]*models.User),
		Applications: make(map[string]*models.Application),
		UserApiKeys:  make(map[string]*models.UserApiKey),
	}
}

func (m *ExampleMockDB) FindUserByEmail(email string) (*models.User, error) {
	m.FindUserCallCount++
	user, exists := m.Users[email]
	if !exists {
		return nil, fmt.Errorf("user not found")
	}
	return user, nil
}

func (m *ExampleMockDB) CreateUser(user *models.User) error {
	m.CreateUserCallCount++
	if m.ShouldFailCreateUser {
		return fmt.Errorf("failed to create user")
	}
	user.Id = uint(len(m.Users) + 1)
	m.Users[user.Email] = user
	return nil
}

func (m *ExampleMockDB) FindApplicationByName(name string) (*models.Application, error) {
	m.FindApplicationCallCount++
	app, exists := m.Applications[name]
	if !exists {
		return nil, fmt.Errorf("application not found")
	}
	return app, nil
}

func (m *ExampleMockDB) CreateApplication(app *models.Application) error {
	m.CreateApplicationCallCount++
	if m.ShouldFailCreateApplication {
		return fmt.Errorf("failed to create application")
	}
	app.Id = uint(len(m.Applications) + 1)
	m.Applications[app.Name] = app
	return nil
}

func (m *ExampleMockDB) CreateUserApiKey(userApiKey *models.UserApiKey) error {
	m.CreateUserApiKeyCallCount++
	if m.ShouldFailCreateUserApiKey {
		return fmt.Errorf("failed to create user api key")
	}
	userApiKey.Id = uint(len(m.UserApiKeys) + 1)
	m.UserApiKeys[userApiKey.ApiKey] = userApiKey
	return nil
}

func (m *ExampleMockDB) FindUserApiKeyByValue(apiKey string) (*models.UserApiKey, error) {
	userApiKey, exists := m.UserApiKeys[apiKey]
	if !exists {
		return nil, fmt.Errorf("api key not found")
	}
	return userApiKey, nil
}

func (m *ExampleMockDB) LoadUserApiKeyRelations(userApiKey *models.UserApiKey) error {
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

// Helper methods
func (m *ExampleMockDB) AddUser(user *models.User) {
	m.Users[user.Email] = user
}

func (m *ExampleMockDB) AddApplication(app *models.Application) {
	m.Applications[app.Name] = app
}

func (m *ExampleMockDB) Reset() {
	m.Users = make(map[string]*models.User)
	m.Applications = make(map[string]*models.Application)
	m.UserApiKeys = make(map[string]*models.UserApiKey)

	m.ShouldFailCreateUser = false
	m.ShouldFailCreateApplication = false
	m.ShouldFailCreateUserApiKey = false

	m.FindUserCallCount = 0
	m.FindApplicationCallCount = 0
	m.CreateUserCallCount = 0
	m.CreateApplicationCallCount = 0
	m.CreateUserApiKeyCallCount = 0
}

// Implementación de la interfaz DatabaseInterface para el mock
var _ database.DatabaseInterface = (*ExampleMockDB)(nil)
