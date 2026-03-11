package seed

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"templates/controllers"
	"templates/database"
	"templates/models"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var SeedCmd = &cobra.Command{
	Use:   "seed",
	Short: "Initialice the database",
	RunE: func(cmd *cobra.Command, args []string) error {
		database.Connect()
		seed(database.DB)
		return nil
	},
}

func seed(database *gorm.DB) {
	users := []models.User{}
	for _, user := range users {
		database.Create(&user)
	}
	templates := loadTemplatesFromJSON("template.json")
	for _, template := range templates.([]models.Template) {
		if err := database.Where("name = ?", template.Name).First(&template).Error; err != nil {
			database.Create(&template)
		}
	}
	components := loadTemplatesFromJSON("components.json")
	for _, component := range components.([]models.Component) {
		if err := database.Where("label = ?", component.Label).First(&component).Error; err != nil {
			database.Create(&component)
		}
	}
	dimensions := loadTemplatesFromJSON(("dimension.json"))
	for _, dimension := range dimensions.([]models.Dimension) {
		if err := database.Where("name = ?", dimension.Name).First(&dimension).Error; err != nil {
			database.Create(&dimension)
		}
	}
	permissions := loadTemplatesFromJSON("permissions.json")
	for _, permission := range permissions.([]models.Permission) {
		if err := database.Where("name = ?", permission.Name).First(&permission).Error; err != nil {
			database.Create(&permission)
		}
	}
	roles := []models.Role{
		{Id: 1, Name: "Super Owner"},
		{Id: 2, Name: "Owner"},
		{Id: 3, Name: "Designer"},
		{Id: 4, Name: "Viewer"},
	}
	for _, role := range roles {
		if err := database.Where("id = ?", role.Id).First(&role).Error; err != nil {
			database.Create(&role)
		}
	}

	type RolePermission struct {
		RoleID       uint `gorm:"column:role_id"`
		PermissionID uint `gorm:"column:permission_id"`
	}
	var _permissions []models.Permission
	if result := database.Find(&_permissions); result.Error != nil {
		log.Fatalf("Error al leer permisos de la DB: %v", result.Error)
	}
	permissionNameToID := make(map[string]uint)
	for _, perm := range _permissions {
		permissionNameToID[perm.Name] = perm.Id
	}
	var _roles []models.Role
	if result := database.Find(&_roles); result.Error != nil {
		log.Fatalf("Error al leer roles de la DB: %v", result.Error)
	}
	roleIDExists := make(map[uint]bool)
	for _, r := range _roles {
		roleIDExists[r.Id] = true
	}
	desiredRolePermissions := map[uint][]string{
		1: { // RoleID 1 (asumimos "Super Owner" en tu tabla 'roles')
			"view_users", "create_users", "edit_users", "delete_users",
			"view_roles", "create_roles", "edit_roles", "delete_roles",
			"view_templates", "create_templates", "edit_templates", "delete_templates",
			"view_components", "create_components", "edit_components", "delete_components",
			"view_warehouses", "create_warehouses", "edit_warehouses", "delete_warehouses",
			"view_applications", "create_applications", "edit_applications", "delete_applications",
			"view_images", "create_images", "edit_images", "delete_images",
			"view_activityLogs", "create_activityLogs", "edit_activityLogs", "delete_activityLogs",
		},
		2: { // RoleID 2 (asumimos "Owner")
			"view_users", "create_users", "edit_users", "delete_users",
			"view_templates", "create_templates", "edit_templates", "delete_templates",
			"view_applications",
			"view_images", "create_images", "edit_images", "delete_images",
		},
		3: { // RoleID 3 (asumimos "Designer")
			"view_templates", "create_templates", "edit_templates", "delete_templates",
		},
		4: { // RoleID 4 (asumimos "Viewer")
			"view_templates",
		},
	}
	insertedCount := 0
	skippedCount := 0
	errorCount := 0
	for roleID, permissionNames := range desiredRolePermissions {
		fmt.Println(roleIDExists[roleID])
		if !roleIDExists[roleID] {
			log.Printf("⚠️ Advertencia: El RoleID %d especificado en la lógica no se encontró en la tabla 'roles'. Saltando sus permisos.", roleID)
			skippedCount += len(permissionNames) // Contamos como "saltados" estos permisos
			continue
		}
		for _, permName := range permissionNames {
			permissionID, ok := permissionNameToID[permName]
			if !ok {
				log.Printf("⚠️ Advertencia: El permiso '%s' para RoleID %d no se encontró en la tabla 'permissions'. Saltando este par.", permName, roleID)
				skippedCount++
				continue
			}
			rp := RolePermission{
				RoleID:       roleID,
				PermissionID: permissionID,
			}
			result := database.Clauses(clause.OnConflict{DoNothing: true}).Create(&rp)
			if result.Error != nil {
				log.Printf("❌ Error al insertar RolePermission (RoleID: %d, PermissionID: %d, Permiso: '%s'): %v", roleID, permissionID, permName, result.Error)
				errorCount++
			} else if result.RowsAffected > 0 {
				insertedCount++
			} else {
				// RowsAffected == 0 significa que el registro ya existía y DoNothing fue activado.
				// No lo contamos como insertado ni como error.
			}
		}
	}

	userRoot := loadTemplatesFromJSON("user.json")
	for _, user := range userRoot.([]models.User) {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
		user.Password = string(hashedPassword)
		if err := database.Where("email = ?", user.Email).First(&user).Error; err != nil {
			user.Password = "$2a$12$iZMLOUa8R0m2/UY9cYqrwerKTDk6oAk/rFVQ2AiSV2Q32wJ9XF/5q"
			database.Create(&user)
		}
	}
	controllers.Yml()
}

func loadTemplatesFromJSON(filePath string) interface{} {
	var path = "./cmd/seed/"
	var templates interface{}
	fmt.Printf("Cargando archivo JSON: %s\n", filePath)
	var templateResult interface{}
	switch filePath {
	case "template.json":
		templates = new([]models.Template)
		templateResult = new([]models.Template)
	case "components.json":
		templates = new([]models.Component)
		templateResult = new([]models.Component)
	case "dimension.json":
		templates = new([]models.Dimension)
		templateResult = new([]models.Dimension)
	case "user.json":
		templates = new([]models.User)
		templateResult = new([]models.User)
	case "permissions.json":
		templates = new([]models.Permission)
		templateResult = new([]models.Permission)
	}

	// Leer el contenido del archivo JSON
	file, err := os.Open(path + filePath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	// Leer el contenido del archivo
	data, err := io.ReadAll(file)
	if err != nil {
		panic(err)
	}
	// Deserializar el contenido JSON en la lista de templates
	if err := json.Unmarshal(data, &templates); err != nil {
		panic(err)
	}
	switch t := templates.(type) {
	case *[]models.Template:
		result := make([]models.Template, 0)
		for _, template := range *t {
			if template.Name != "" {
				result = append(result, models.Template{
					Name:    template.Name,
					Content: template.Content, //[]byte(template.Body), // Convertir el cuerpo a []byte
				})
			}
		}
		templateResult = result

	case *[]models.Component:
		result := make([]models.Component, 0)
		for _, template := range *t {
			result = append(result, models.Component{
				TypeReport:   template.TypeReport,
				Label:        template.Label,
				Category:     template.Category,
				Attributes:   template.Attributes,
				Style:        template.Style,
				Type:         template.Type,
				TagName:      template.TagName,
				Removable:    template.Removable,
				Draggable:    template.Draggable,
				Copyable:     template.Copyable,
				Dropable:     template.Dropable,
				Content:      template.Content,
				Columns:      template.Columns,
				Data:         template.Data,
				Placeholders: template.Placeholders,
			})
		}
		templateResult = result
	case *[]models.Dimension:
		result := make([]models.Dimension, 0)
		for _, template := range *t {
			result = append(result, models.Dimension{
				Name:      template.Name,
				Dimension: template.Dimension,
			})
		}
		templateResult = result
	case *[]models.User:
		result := make([]models.User, 0)
		for _, template := range *t {
			result = append(result, models.User{
				FirstName: template.FirstName,
				LastName:  template.LastName,
				Email:     template.Email,
				Password:  template.Password,
				RoleId:    template.RoleId,
			})
		}
		templateResult = result
	case *[]models.Permission:
		result := make([]models.Permission, 0)
		for _, template := range *t {
			result = append(result, models.Permission{
				Id:   template.Id,
				Name: template.Name,
			})
		}
		templateResult = result
	}
	return templateResult
}
