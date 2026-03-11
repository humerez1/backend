package database

import (
	"templates/models"

	"gorm.io/gorm"
)

// DatabaseInterface define las operaciones de base de datos necesarias para el servicio
type DatabaseInterface interface {
	// User operations
	FindUserByEmail(email string) (*models.User, error)
	CreateUser(user *models.User) error

	// Application operations
	FindApplicationByName(name string) (*models.Application, error)
	CreateApplication(app *models.Application) error

	// UserApiKey operations
	CreateUserApiKey(userApiKey *models.UserApiKey) error
	FindUserApiKeyByValue(apiKey string) (*models.UserApiKey, error)
	LoadUserApiKeyRelations(userApiKey *models.UserApiKey) error
}

// GormDatabase implementa DatabaseInterface usando GORM
type GormDatabase struct {
	db *gorm.DB
}

// NewGormDatabase crea una nueva instancia de GormDatabase
func NewGormDatabase(db *gorm.DB) *GormDatabase {
	return &GormDatabase{db: db}
}

// User operations
func (g *GormDatabase) FindUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := g.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (g *GormDatabase) CreateUser(user *models.User) error {
	return g.db.Create(user).Error
}

// Application operations
func (g *GormDatabase) FindApplicationByName(name string) (*models.Application, error) {
	var app models.Application
	err := g.db.Where("name = ?", name).First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (g *GormDatabase) CreateApplication(app *models.Application) error {
	return g.db.Create(app).Error
}

// UserApiKey operations
func (g *GormDatabase) CreateUserApiKey(userApiKey *models.UserApiKey) error {
	return g.db.Create(userApiKey).Error
}

func (g *GormDatabase) FindUserApiKeyByValue(apiKey string) (*models.UserApiKey, error) {
	var userApiKey models.UserApiKey
	err := g.db.Preload("User").Preload("Application").Where("api_key = ?", apiKey).First(&userApiKey).Error
	if err != nil {
		return nil, err
	}
	return &userApiKey, nil
}

func (g *GormDatabase) LoadUserApiKeyRelations(userApiKey *models.UserApiKey) error {
	return g.db.Preload("User").Preload("Application").First(userApiKey, userApiKey.Id).Error
}

// GetDB retorna la instancia global de la base de datos
func GetDB() DatabaseInterface {
	return NewGormDatabase(DB)
}
