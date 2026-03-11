package services

import (
	"templates/database"
	"templates/models"

	"golang.org/x/crypto/bcrypt"
)

type AuthServicesInterface interface {
	PostRegister(user *models.User) (*models.User, error)
	SetPassword(user *models.User, password string) error
	GetByEmail(user *models.User, email string) (*models.User, error)
	GetById(user *models.User, id uint) (*models.User, error)
	PutUser(user *models.User) error
	PutPassword(user *models.User) error
	ComparePassword(user *models.User, password string) error
}

type AuthService struct{}

func (as *AuthService) PostRegister(user *models.User) (*models.User, error) {
	if err := database.DB.Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (as *AuthService) SetPassword(user *models.User, password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashedPassword)
	return nil
}

func (as *AuthService) GetByEmail(user *models.User, email string) (*models.User, error) {
	err := database.DB.Where("email = ?", email).Preload("Role").First(&user).Error
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (as *AuthService) GetById(user *models.User, id uint) (*models.User, error) {
	err := database.DB.Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (as *AuthService) PutUser(user *models.User) error {
	err := database.DB.Updates(user).Error
	if err != nil {
		return err
	}
	return nil
}

func (as *AuthService) PutPassword(user *models.User) error {
	err := database.DB.Updates(&user).Error
	if err != nil {
		return err
	}
	return nil
}

func (as *AuthService) ComparePassword(user *models.User, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
}
