package routes

import (
	"templates/controllers"
	"templates/middlewares"
	"templates/services"

	"github.com/gofiber/fiber/v2"
)

func Setup(app *fiber.App) {

	app.Static("/docs", "./docs")

	app.Static("/assets/imgs", "./assets/imgs")

	keycloakController := &controllers.KeycloakController{
		KeycloakService: services.GetKeycloakService(),
		AuthService:     &services.AuthService{},
	}

	api := app.Group("/api")
	v1 := api.Group("/v1")

	keycloak := v1.Group("/keycloak")
	keycloak.Post("/register", keycloakController.HandleKeycloakCreateUser)
	keycloak.Get("/register", keycloakController.HandleRegister)
	keycloak.Get("/login", keycloakController.HandleLogin)
	keycloak.Post("/logout", keycloakController.HandleLogout)
	keycloak.Get("/validate", keycloakController.HandleValidateToken)
	keycloak.Get("/callback", keycloakController.HandleCallback)

	users := v1.Group("/users")
	templates := v1.Group("/templates")
	roles := v1.Group("/roles")
	dimensions := v1.Group("/dimensions")
	applications := v1.Group("/applications")
	warehouses := v1.Group("/warehouses")
	permissions := v1.Group("/permissions")
	images := v1.Group("/images")
	apikeys := v1.Group("/apikeys")
	activityLogs := v1.Group("/activitylogs")

	apiKeyController := &controllers.ApiKeyController{
		ApiKeyService: services.NewApiKeyServiceWithGlobalDB(),
	}
	apikeys.Post("/generate", apiKeyController.GenerateApiKey)
	apikeys.Get("/validate", apiKeyController.ValidateApiKey)

	// Ejemplo de ruta protegida con API key
	applyApiKeyMiddleware := &middlewares.ApplyApiKeyMiddlewareStruct{
		ApiKeyMiddleware: &middlewares.ApiKeyMiddlewareStruct{
			ApiKeyService: services.NewApiKeyServiceWithGlobalDB(),
		},
	}

	// Grupo de rutas protegidas que requieren API key
	protected := v1.Group("/protected")
	protected.Use(applyApiKeyMiddleware.RequireApiKey)

	// Ejemplo de endpoint protegido
	protected.Get("/user-info", func(c *fiber.Ctx) error {
		user := c.Locals("user")
		application := c.Locals("application")
		return c.JSON(fiber.Map{
			"message":     "Access granted",
			"user":        user,
			"application": application,
		})
	})

	authController := &controllers.AuthController{
		AuthService: &services.AuthService{},
	}
	v1.Post("/register", authController.Register)
	v1.Post("/login", authController.Login)

	applyAuthMiddleware := &services.ApplyAuthMiddlewareStruct{
		AuthMiddleware: &middlewares.AuthMiddlewareStruct{},
	}
	app.Use(applyAuthMiddleware.IsAuthenticated)

	users.Put("/info", authController.UpdateInfo)
	users.Put("/password", authController.UpdatePassword)

	componentController := &controllers.ComponentController{
		ComponentService: &services.ComponentService{},
	}

	templates.Post("/getcomponents/", componentController.GetComponents)

	templateController := &controllers.TemplateController{
		TemplateService: &services.TemplateService{},
	}

	templates.Get("/gettemplates/", templateController.GetTemplates)
	templates.Post("/posttemplates/", templateController.PostTemplates)
	templates.Get("/gettemplates/:name", templateController.GetTemplate)
	templates.Get("/gettemplatesId/:id", templateController.GetTemplateId)

	templates.Post("/templatesave/", templateController.TemplateSave)
	templates.Post("/postupdatetemplate", templateController.UpdateTemplate)

	v1.Post("/getPdf", templateController.GetPdf)

	// v1.Get("/getWidget", controllers.GetWidget)

	v1.Get("/user", authController.User)
	v1.Post("/logout", authController.Logout)

	v1.Get("/demouser", authController.User)
	v1.Post("/demologout", authController.Logout)

	emailController := &controllers.MailController{
		MailService: &services.MailService{},
	}
	users.Post("/sendenail", emailController.GetSendMailCtrl)

	userController := &controllers.UserController{
		UserService: &services.UserService{},
	}
	users.Get("", userController.AllUsers)
	users.Post("", userController.CreateUser)
	users.Get("/:id", userController.GetUser)
	users.Put("/:id", userController.UpdateUser)
	users.Delete("/:id", userController.DeleteUser)
	users.Patch("/:id", userController.RestoreUser)
	users.Get("/email/:email", userController.GetByEmail)
	users.Post("/sendemailinvite", userController.GetByEmailInvitation)
	users.Post("filter", userController.AllUsersFilter)

	roleController := &controllers.RoleController{
		RoleService: &services.RoleService{},
	}
	roles.Get("", roleController.AllRoles)
	roles.Post("", roleController.CreateRole)
	roles.Get("/:id", roleController.GetRole)
	roles.Put("/:id", roleController.UpdateRole)
	roles.Delete("/:id", roleController.DeleteRole)
	roles.Patch("/:id", roleController.RestoreRole)

	permissionsController := &controllers.PermissionsController{
		Service: &services.PermissionsService{},
	}
	permissions.Get("", permissionsController.AllPermissions)

	dimensionController := &controllers.DimensionController{
		DimensionService: &services.DimensionService{},
	}
	dimensions.Get("", dimensionController.AllDimension)
	dimensions.Get("/:id", dimensionController.GetDimension)

	imageController := &controllers.ImageController{
		ImageService: &services.ImageService{},
	}
	images.Get("", imageController.AllImages)
	images.Post("/upload", imageController.Upload)
	images.Get("/image", imageController.GetImage)
	images.Delete("/:id", imageController.DeleteImage)
	images.Put("/:id", imageController.UpdateImage)
	// app.Patch("/api/images/:id", imageController.RestoreImage)

	applicationController := &controllers.ApplicationController{
		ApplicationService: &services.ApplicationService{},
	}
	applications.Get("", applicationController.AllApplications)
	applications.Post("", applicationController.CreateApplication)
	applications.Put("/:id", applicationController.UpdateApplication)
	applications.Delete("/:id", applicationController.DeleteApplication)
	applications.Patch("/:id", applicationController.RestoreApplication)

	warehouseController := &controllers.WarehouseController{
		WarehouseService: &services.WarehouseService{},
	}
	warehouses.Get("", warehouseController.AllWarehouses)
	warehouses.Post("", warehouseController.CreateWarehouse)
	warehouses.Put("/:id", warehouseController.UpdateWarehouse)
	warehouses.Delete("/:id", warehouseController.DeleteWarehouse)
	warehouses.Patch("/:id", warehouseController.RestoreWarehouse)

	activityLogController := &controllers.ActivityLogController{
		ActivityLogService: &services.ActivityLogService{},
	}
	activityLogs.Get("", activityLogController.AllActivityLogs)
}
