package services

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"templates/database"
	"templates/models"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type ApiKeyServiceInterface interface {
	GenerateApiKey(email string, appName string) (*models.UserApiKey, error)
	ValidateUserAndApp(email string, appName string) (*models.User, *models.Application, error)
	CreateUserApiKey(userId uint, applicationId uint, apiKey string) (*models.UserApiKey, error)
	GetApiKeyByValue(apiKey string) (*models.UserApiKey, error)
	IsApiKeyValid(userApiKey *models.UserApiKey) bool
	CreateUserIfNotExists(email string) (*models.User, error)
	CreateApplicationIfNotExists(appName string) (*models.Application, error)
	GetOrCreateUserAndApp(email string, appName string) (*models.User, *models.Application, error)
}

type ApiKeyService struct {
	db database.DatabaseInterface
}

// NewApiKeyService crea una nueva instancia del servicio
func NewApiKeyService(db database.DatabaseInterface) *ApiKeyService {
	return &ApiKeyService{db: db}
}

// NewApiKeyServiceWithGlobalDB crea una nueva instancia usando la BD global
func NewApiKeyServiceWithGlobalDB() *ApiKeyService {
	return &ApiKeyService{db: database.GetDB()}
}

func (as *ApiKeyService) GenerateApiKey(email string, appName string) (*models.UserApiKey, error) {
	// Obtener o crear el usuario y la aplicación
	user, application, err := as.GetOrCreateUserAndApp(email, appName)
	if err != nil {
		return nil, err
	}

	// Generar una API key aleatoria
	apiKeyBytes := make([]byte, 32)
	if _, err := rand.Read(apiKeyBytes); err != nil {
		return nil, fmt.Errorf("error generating api key: %v", err)
	}
	apiKey := hex.EncodeToString(apiKeyBytes)

	// Crear el registro de la API key
	userApiKey, err := as.CreateUserApiKey(user.Id, application.Id, apiKey)
	if err != nil {
		return nil, err
	}

	return userApiKey, nil
}

func (as *ApiKeyService) ValidateUserAndApp(email string, appName string) (*models.User, *models.Application, error) {
	// Verificar que el usuario existe
	user, err := as.db.FindUserByEmail(email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil, fmt.Errorf("user with email %s not found", email)
		}
		return nil, nil, fmt.Errorf("error finding user: %v", err)
	}

	// Verificar que la aplicación existe
	application, err := as.db.FindApplicationByName(appName)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil, fmt.Errorf("application %s not found", appName)
		}
		return nil, nil, fmt.Errorf("error finding application: %v", err)
	}

	return user, application, nil
}

func (as *ApiKeyService) CreateUserApiKey(userId uint, applicationId uint, apiKey string) (*models.UserApiKey, error) {
	userApiKey := &models.UserApiKey{
		UserId:        userId,
		ApplicationId: applicationId,
		ApiKey:        apiKey,
		ExpiresAt:     time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC), // API key sin expiración práctica
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	err := as.db.CreateUserApiKey(userApiKey)
	if err != nil {
		return nil, fmt.Errorf("error creating user api key: %v", err)
	}

	// Cargar las relaciones
	err = as.db.LoadUserApiKeyRelations(userApiKey)
	if err != nil {
		return nil, fmt.Errorf("error loading user api key relations: %v", err)
	}

	return userApiKey, nil
}

func (as *ApiKeyService) GetApiKeyByValue(apiKey string) (*models.UserApiKey, error) {
	userApiKey, err := as.db.FindUserApiKeyByValue(apiKey)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("api key not found")
		}
		return nil, fmt.Errorf("error finding api key: %v", err)
	}
	return userApiKey, nil
}

func (as *ApiKeyService) IsApiKeyValid(userApiKey *models.UserApiKey) bool {
	return time.Now().Before(userApiKey.ExpiresAt)
}

func (as *ApiKeyService) CreateUserIfNotExists(email string) (*models.User, error) {
	// Intentar encontrar el usuario existente
	user, err := as.db.FindUserByEmail(email)
	if err == nil {
		// El usuario ya existe
		return user, nil
	}

	if err != gorm.ErrRecordNotFound {
		// Error diferente a "no encontrado"
		return nil, fmt.Errorf("error checking user existence: %v", err)
	}

	// El usuario no existe, crear uno nuevo
	// Extraer nombre del email (parte antes del @)
	emailParts := strings.Split(email, "@")
	defaultName := emailParts[0]

	// Generar una contraseña por defecto
	defaultPassword := "TempPassword123!"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(defaultPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("error generating default password: %v", err)
	}

	// Crear el usuario con valores por defecto
	newUser := models.User{
		FirstName: defaultName,
		LastName:  "User",
		Email:     email,
		Password:  string(hashedPassword),
		RoleId:    1, // Asumir rol por defecto con ID 1
	}

	err = as.db.CreateUser(&newUser)
	if err != nil {
		return nil, fmt.Errorf("error creating user: %v", err)
	}

	return &newUser, nil
}

func (as *ApiKeyService) CreateApplicationIfNotExists(appName string) (*models.Application, error) {
	// Intentar encontrar la aplicación existente
	application, err := as.db.FindApplicationByName(appName)
	if err == nil {
		// La aplicación ya existe
		return application, nil
	}

	if err != gorm.ErrRecordNotFound {
		// Error diferente a "no encontrado"
		return nil, fmt.Errorf("error checking application existence: %v", err)
	}

	// La aplicación no existe, crear una nueva
	newApplication := models.Application{
		Name: appName,
	}

	err = as.db.CreateApplication(&newApplication)
	if err != nil {
		return nil, fmt.Errorf("error creating application: %v", err)
	}

	return &newApplication, nil
}

func (as *ApiKeyService) GetOrCreateUserAndApp(email string, appName string) (*models.User, *models.Application, error) {
	// Crear o obtener el usuario
	user, err := as.CreateUserIfNotExists(email)
	if err != nil {
		return nil, nil, err
	}

	// Crear o obtener la aplicación
	application, err := as.CreateApplicationIfNotExists(appName)
	if err != nil {
		return nil, nil, err
	}

	return user, application, nil
}
