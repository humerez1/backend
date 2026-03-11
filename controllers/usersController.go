package controllers

import (
	"fmt"
	"strconv"
	"templates/controllers/response"
	"templates/database"
	"templates/middlewares"
	"templates/models"
	core "templates/models/shared"
	"templates/services"

	"github.com/gofiber/fiber/v2"
)

type UserController struct {
	UserService services.UserServicesInterface
}

func (uc *UserController) AllUsers(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "users")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	page, _ := strconv.Atoi(c.Query("page", "1"))
	users := uc.UserService.GetUsers(page, userId)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Users retrieved successfully",
		Data:    users,
	})
}

func (uc *UserController) GetByEmail(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	_, err := applyAuthMiddleware.IsAuthorized(c, "users")
	if err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	email := c.Params("email")
	authControllerLogin :=
		AuthController{
			AuthService: &services.AuthService{}, // asegúrate de tener tu servicio inicializado y pasado aquí para el login
		}
	var user models.User
	authControllerLogin.AuthService.GetByEmail(&user, email)
	if user.Id == 0 {
		return c.JSON((response.ResponseHTTP{
			Success: false,
			Message: "User no found ",
			Data:    nil,
		}))
	}
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "User find successfully",
		Data:    user,
	})
}

func (uc *UserController) GetByEmailInvitation(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "users")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	// fmt.Println("fmt.Println(c.Body());;;; ", c.Body())
	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Err: ", err.Error())
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	// fmt.Println("DATAAAAA: ", data)
	fmt.Println(data["email"])
	authControllerLogin := AuthController{
		AuthService: &services.AuthService{},
	}
	var user models.User
	authControllerLogin.AuthService.GetByEmail(&user, data["email"].(string))
	// fmt.Println("user", user)
	// fmt.Println("user", user.Id)
	if user.Id == 0 {
		list := data["applications"].([]interface{})
		var listId = []int{}
		applications := make([]models.Application, len(list))
		for i, applicationsId := range list {
			idFloat, ok := applicationsId.(float64)
			if !ok {
				return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
					Success: false,
					Message: "Invalid application ID",
					Data:    nil,
				})
			}
			id := int(idFloat)
			applications[i] = models.Application{
				Id: uint(id),
			}
			listId = append(listId, id)
		}
		roleIdFloat, ok := data["role_id"].(float64)
		if !ok {
			return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
				Success: false,
				Message: "invalid role_id",
				Data:    nil,
			})
		}
		roleId := uint(roleIdFloat)
		if err := uc.UserService.VerifyApplicationExists(listId); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
				Success: false,
				Message: "some of the applications do not exist",
				Data:    nil,
			})
		}
		// fmt.Println("Role ID : ", data["role_id"].(uint))

		userCurrent := models.User{
			FirstName:    data["first_name"].(string),
			LastName:     data["last_name"].(string),
			Email:        data["email"].(string),
			Status:       "pending",
			Password:     "", // vacío porque el login fue por Keycloak
			RoleId:       roleId,
			Applications: applications,
			Admins: []*models.User{
				{
					Id: uint(userId),
				},
			},
		}
		responseData, err := authControllerLogin.AuthService.PostRegister(&userCurrent)
		if err != nil {
			return c.JSON((response.ResponseHTTP{
				Success: false,
				Message: "User no register ",
				Data:    nil,
			}))
		}
		fmt.Println("SIIIIIIIIuserRespons____________\n", responseData)
		user = *responseData
	}
	fmt.Println("user: ", user)

	authControllerEmail := MailController{
		MailService: &services.MailService{}, // asegúrate de tener tu servicio inicializado y pasado aquí para el login
	}

	err = authControllerEmail.MailService.SendRegistrationEmail(user.Email, user.FirstName, user.LastName, user.Password)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "No se pudo enviar el correo: " + err.Error()})
	}

	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "User find successfully",
		Data:    user,
	})
}

func (uc *UserController) AllUsersFilter(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	_, err := applyAuthMiddleware.IsAuthorized(c, "users")
	if err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}

	var filter core.FilterRequestModelUserr[core.FilterModelUser]

	if err := c.BodyParser(&filter); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Invalid input",
		})
	}

	db := database.DB.Model(&models.User{})
	offset := (filter.Config.Page - 1) * filter.Config.Rows
	database.ApplyWhere(filter.Filter.Id, "id", db)
	database.ApplyWhere(filter.Filter.FirstName, "first_name", db)
	database.ApplyWhere(filter.Filter.LastName, "last_name", db)
	database.ApplyWhere(filter.Filter.Email, "email", db)
	database.ApplyWhere(filter.Filter.Status, "status", db)
	database.ApplyWhere(filter.Filter.RoleId, "role_id", db)
	database.ApplyWhere(filter.Filter.Applications, "applications", db)
	database.ApplyWhereDate(filter.Filter.Created_at, "created_at", db)
	database.ApplyWhereDate(filter.Filter.Updated_at, "updated_at", db)
	database.ApplyWhere(filter.Filter.Deleted_at, "deleted_at", db)

	// page, _ := strconv.Atoi(c.Query("page", "1"))
	// users := uc.UserService.GetUsers(page, userId)
	// fmt.Println(users)
	columnMap := map[string]string{
		"id":           "id",
		"first_name":   "first_name",
		"last_name":    "last_name",
		"email":        "email",
		"status":       "status",
		"applications": "applications",
		"role_id":      "role_id",
		"created_at":   "created_at",
		"updated_at":   "updated_at",
	}

	if err := database.ProcessOrder(filter.Config.SortField, columnMap, db); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
		})
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
		})
	}
	fmt.Println("************************")

	var data []models.User
	if err := db.Debug().
		Offset(offset).
		Limit(filter.Config.Rows).
		Preload("Role").Preload("Applications").Preload("Admins").
		Find(&data).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
		})
	}

	responseData := core.ResponseModel{
		Data: data,
		Metadata: core.MetaData{
			TotalRecords: int(total),
			Page:         filter.Config.Page,
			Rows:         filter.Config.Rows,
		},
	}

	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Users retrieved successfully",
		Data:    responseData,
	})
}

func (uc *UserController) CreateUser(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "users")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	var userDto fiber.Map
	if err := c.BodyParser(&userDto); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	list := userDto["applications"].([]interface{})
	var listId = []int{}
	applications := make([]models.Application, len(list))
	for i, applicationsId := range list {
		id, _ := strconv.Atoi(applicationsId.(string))
		applications[i] = models.Application{
			Id: uint(id),
		}
		listId = append(listId, id)
	}
	roleIdFloat, ok := userDto["role_id"].(float64)
	if !ok {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "invalid role_id",
			Data:    nil,
		})
	}
	roleId := uint(roleIdFloat)
	if err := uc.UserService.VerifyApplicationExists(listId); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "some of the applications do not exist",
			Data:    nil,
		})
	}
	user := models.User{
		FirstName:    userDto["first_name"].(string),
		LastName:     userDto["last_name"].(string),
		Email:        userDto["email"].(string),
		RoleId:       roleId,
		Applications: applications,
		Admins: []*models.User{
			{
				Id: uint(userId),
			},
		},
	}
	if err := uc.UserService.PutPassword(&user, "1234"); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	createUser, err := uc.UserService.PostUser(&user)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "User created successfully",
		Data:    createUser,
	})
}

func (uc *UserController) GetUser(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "users")
	if err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	id, _ := strconv.Atoi(c.Params("id"))
	var user models.User
	if _, err := uc.UserService.GetId(&user, uint(id)); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "User retrieved successfully",
		Data:    user,
	})
}

func (uc *UserController) UpdateUser(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "users")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	id, _ := strconv.Atoi(c.Params("id"))
	// var user models.User
	var userDto fiber.Map
	if err := c.BodyParser(&userDto); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	list := userDto["applications"].([]interface{})
	var listId = []int{}
	applications := make([]models.Application, len(list))
	for i, applicationsId := range list {
		id, _ := strconv.Atoi(applicationsId.(string))
		applications[i] = models.Application{
			Id: uint(id),
		}
		listId = append(listId, id)
	}
	roleIdFloat, ok := userDto["role_id"].(float64)
	if !ok {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "invalid role_id",
			Data:    nil,
		})
	}
	roleId := uint(roleIdFloat)
	if err := uc.UserService.VerifyApplicationExists(listId); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "some of the applications do not exist",
			Data:    nil,
		})
	}
	user := models.User{
		// FirstName:    userDto["first_name"].(string),
		// LastName:     userDto["last_name"].(string),
		// Email:        userDto["email"].(string),
		RoleId:       roleId,
		Applications: applications,
	}
	fmt.Println(user)
	if _, err := uc.UserService.PutUser(&user, uint(id)); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	// if _, err := uc.UserService.PutUser(&user, uint(id)); err != nil {
	// 	return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
	// 		Success: false,
	// 		Message: err.Error(),
	// 		Data:    nil,
	// 	})
	// }
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "User updated successfully",
		Data:    user,
	})
}

func (uc *UserController) DeleteUser(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "users")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	id, _ := strconv.Atoi(c.Params("id"))
	var user models.User
	if _, err := uc.UserService.DeleteUser(&user, uint(id)); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	return nil
}

func (uc *UserController) RestoreUser(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "users")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	id, _ := strconv.Atoi(c.Params("id"))
	var user models.User
	if err := uc.UserService.RestoreUser(&user, uint(id)); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	return nil
}
