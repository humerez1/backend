package services

import (
	"errors"
	"templates/database"
	"templates/models"

	"gorm.io/gorm"
)

type RoleServiceInterface interface {
	GetRoles() ([]models.Role, error)
	PostRole(role *models.Role) (*models.Role, error)
	PutRole(role *models.Role) error
	DeleteRole(role *models.Role) error
	GetPermissionsRole(role *models.Role) (*models.Role, error)
	GetRoleById(role *models.Role, id uint) (*models.Role, error)
	DeleteRolById(role *models.Role, id uint) error
	RestoreRole(role *models.Role, id uint) error
}

type RoleService struct{}

func (r *RoleService) GetRoles() ([]models.Role, error) {
	var roles []models.Role
	err := database.DB.Preload("Permissions").Find(&roles).Error
	if err != nil {
		return nil, err
	}
	return roles, nil
}

func (r *RoleService) PostRole(role *models.Role) (*models.Role, error) {
	roleId, err := r.getLastRoleId()
	if err != nil {
		return nil, err
	}
	role.Id = roleId
	err = database.DB.Create(&role).Error
	if err != nil {
		return nil, err
	}
	return role, nil
}

func (r *RoleService) GetPermissionsRole(role *models.Role) (*models.Role, error) {
	err := r.findRole(role)
	if err != nil {
		return nil, err
	}
	err = database.DB.Preload("Permissions").Find(&role).Error
	if err != nil {
		return nil, err
	}
	return role, nil
}

func (r *RoleService) PutRole(role *models.Role) error {
	err := r.findRole(role)
	if err != nil {
		return err
	}
	err = database.DB.Updates(&role).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *RoleService) DeleteRole(role *models.Role) error {
	err := r.findRole(role)
	if err != nil {
		return err
	}
	err = database.DB.Delete(&role).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *RoleService) DeleteRolById(role *models.Role, id uint) error {
	err := r.findRole(role)
	if err != nil {
		return err
	}
	err = database.DB.Table("role_permissions").Where("role_id = ?", id).Delete(&role).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *RoleService) GetRoleById(role *models.Role, id uint) (*models.Role, error) {
	err := r.findRole(role)
	if err != nil {
		return nil, err
	}
	err = database.DB.Preload("Permissions").First(&role, id).Error
	if err != nil {
		return nil, err
	}
	return role, nil
}

func (r *RoleService) RestoreRole(role *models.Role, id uint) error {
	err := r.findRoleWithDeleted(role)
	if err != nil {
		return err
	}
	err = database.DB.Model(role).Unscoped().Where("id = ?", id).Update("deleted_at", nil).Error
	if err != nil {
		return err
	}
	return nil
}
func (r *RoleService) getLastRoleId() (uint, error) {
	var lastRole models.Role
	err := database.DB.Last(&lastRole).Error
	if err != nil {
		return 0, err
	}
	return lastRole.Id + 1, nil
}
func (r *RoleService) findRole(role *models.Role) error {
	err := database.DB.First(&role).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("role not found")
		}
		return err
	}
	return nil
}
func (r *RoleService) findRoleWithDeleted(role *models.Role) error {
	err := database.DB.Unscoped().First(&role).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("role not found")
		}
		return err
	}
	return nil
}
