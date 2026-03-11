package services

import (
	"errors"
	"fmt"
	"math"
	"templates/database"
	"templates/models"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserServicesInterface interface {
	GetUsers(page int, id uint) fiber.Map
	PostUser(user *models.User) (*models.User, error)
	PutPassword(user *models.User, password string) error
	GetId(user *models.User, id uint) (*models.User, error)
	PutActiveUser(user *models.User, id uint) (*models.User, error)
	PutUser(user *models.User, id uint) (*models.User, error)
	DeleteUser(user *models.User, id uint) (*models.User, error)
	Take(db *gorm.DB, limit int, offset int, id uint) interface{}
	Count(db *gorm.DB) int64
	GetRole(db *gorm.DB) error
	RestoreUser(user *models.User, id uint) error
	VerifyApplicationExists(applications []int) error
	TakeUser(db *gorm.DB, limit int, offset int, adminId uint) interface{}
	CountUser(db *gorm.DB, adminId uint) int64
}

type UserService struct{}

func (u *UserService) GetUsers(page int, id uint) fiber.Map {
	limit := 15
	offset := (page - 1) * limit
	data := u.TakeUser(database.DB, limit, offset, id)
	total := u.CountUser(database.DB, id)
	return fiber.Map{
		"data": data,
		"meta": fiber.Map{
			"total":     total,
			"page":      page,
			"last_page": math.Ceil(float64(total) / float64(limit)),
		},
	}
	// return models.PaginateUser(database.DB, u, page, id)
}

func (u *UserService) PostUser(user *models.User) (*models.User, error) {
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if user.Id > 0 {
		err = database.DB.Preload("Role").Preload("Applications").Preload("Admins").First(user, user.Id).Error
		if err != nil {
			return nil, err
		}
	}
	return user, nil
}

func (u *UserService) PutPassword(user *models.User, password string) error {
	
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashedPassword) // Convertir a string antes de asignar
	return nil
}

func (u *UserService) GetId(user *models.User, id uint) (*models.User, error) {
	// err := database.DB.Preload("Applications").Preload("Admins").Table("users").Joins("JOIN user_admins ON user_admins.subordinate_id = users.id").Where("user_admins.admin_id = ?", id).First(&user).Error
	err := database.DB.Preload("Applications").Preload("Admins").Preload("Subordinates").First(user, id).Error
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (u *UserService) PutActiveUser(user *models.User, id uint) (*models.User, error) {
	var existingUser models.User
	if err := database.DB.First(&existingUser, id).Error; err != nil {
		fmt.Println(err.Error())
		return nil, err
	}
	activateData := map[string]interface{}{
		"status": "active",
	}
	if err := database.DB.Model(&existingUser).Updates(activateData).Error; err != nil {
		return nil, err
	}

	return &existingUser, nil
}

func (u *UserService) PutUser(user *models.User, id uint) (*models.User, error) {
	var existingUser models.User
	if err := database.DB.First(&existingUser, id).Error; err != nil {
		return nil, err
	}
	updateData := map[string]interface{}{
		"first_name": user.FirstName,
		"last_name":  user.LastName,
		"email":      user.Email,
		"role_id":    user.RoleId,
	}
	if err := database.DB.Model(&existingUser).Updates(updateData).Error; err != nil {
		return nil, err
	}
	if len(user.Applications) > 0 {
		if err := database.DB.Model(&existingUser).Association("Applications").Replace(user.Applications); err != nil {
			return nil, err
		}
	}

	return &existingUser, nil
}

func (u *UserService) DeleteUser(user *models.User, id uint) (*models.User, error) {
	err := database.DB.Where("id = ?", id).Delete(&user).Error
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (u *UserService) Take(db *gorm.DB, limit int, offset int, id uint) interface{} {
	var users []models.User
	db.Offset(offset).Limit(limit).Find(&users)
	return users
}

func (u *UserService) Count(db *gorm.DB) int64 {
	var total int64
	db.Model(&models.User{}).Count(&total)
	return total
}

func (u *UserService) GetRole(db *gorm.DB) error {
	err := db.Preload("Role").Find(&u).Error
	if err != nil {
		return err
	}
	return nil
}

func (u *UserService) RestoreUser(user *models.User, id uint) error {
	err := database.DB.Model(user).Unscoped().Where("id = ?", id).Update("deleted_at", nil).Error
	if err != nil {
		return err
	}
	return nil
}

func (u *UserService) VerifyApplicationExists(listId []int) error {
	var count int64
	if len(listId) == 0 {
		return errors.New("vacio")
	}
	database.DB.Model(&models.Application{}).Where("id IN (?)", listId).Count(&count)
	if count != int64(len(listId)) {
		return errors.New("algunos IDs no se encuentran en la tabla Application")
	}
	return nil
}
func (u *UserService) TakeUser(db *gorm.DB, limit int, offset int, id uint) interface{} {
	var users []models.User
	db.Joins("JOIN user_admins ON user_admins.subordinate_id = users.id").
		Where("user_admins.admin_id = ?", id).
		Preload("Role").Preload("Applications").
		Preload("Admins").Preload("Subordinates"). // Added Preload for Admins and Subordinates
		Offset(offset).Limit(limit).
		Find(&users)
	return users
}

func (u *UserService) CountUser(db *gorm.DB, id uint) int64 {
	var total int64
	db.Model(&models.User{}).
		Joins("JOIN user_admins ON user_admins.subordinate_id = users.id").
		Where("user_admins.admin_id = ?", id).
		Count(&total)
	return total
}
