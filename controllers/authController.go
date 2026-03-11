package controllers

import (
	"fmt"
	"strconv"
	"templates/controllers/response"
	"templates/dto"
	"templates/models"
	"templates/services"
	"templates/util"
	"time"

	"github.com/gofiber/fiber/v2"
)

type AuthController struct {
	AuthService services.AuthServicesInterface
}

/*
Register registra un nuevo usuario

@Summary Registro de usuario
@Description Registra un nuevo usuario con nombre, email y contraseña
@Tag Auth
@Accept json
@Produce json
@Param input body map[string]string true "Datos del usuario: first_name, last_name, email, password, password_confirm"
@Success 200 {object} response.ResponseHTTP
@Failure 400 {object} response.ResponseHTTP
@Router /api/register [post]
*/
func (ac *AuthController) Register(c *fiber.Ctx) error {
	var data map[string]string
	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	if data["password"] != data["password_confirm"] {
		c.Status(400)
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "passwords do not watch",
			Data:    nil,
		})
	}
	user := models.User{
		FirstName: data["first_name"],
		LastName:  data["last_name"],
		Email:     data["email"],
		RoleId:    3,
	}
	if err := ac.AuthService.SetPassword(&user, data["password"]); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	ac.AuthService.PostRegister(&user)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Successfully registered",
		Data:    user,
	})
}

// Login autentica a un usuario
//
// @Summary Login de usuario
// @Description Inicia sesión usando email y contraseña y devuelve un JWT
// @Tag Auth
// @Accept json
// @Produce json
// @Param input body dto.LoginRequest true "Credenciales del usuario"
// @Success 200 {object} response.ResponseHTTP
// @Failure 400 {object} response.ResponseHTTP
// @Router /api/v1/login [post]
func (ac *AuthController) Login(c *fiber.Ctx) error {
	var data dto.LoginRequest
	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	} //fmt.Println(data)
	var user models.User
	ac.AuthService.GetByEmail(&user, data.Email)
	if user.Id == 0 {
		c.Status(400)
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "not found",
			Data:    nil,
		})
	}
	// para keycloak no se necesita comparar la contraseña
	// pero lo dejo por si se quiere usar autenticación local
	/*if err := ac.AuthService.ComparePassword(&user, data.Password); err != nil {
		c.Status(400)
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "incorrect password",
			Data:    nil,
		})
	}*/
	fmt.Printf("user.Id: %v\n", user.Id)
	applyJWT := util.ApplyJWTStruct{
		JWT: &util.JWTStruct{},
	}
	token, err := applyJWT.JWT.GenerateJwt(strconv.Itoa(int(user.Id)))
	if err != nil {
		return c.SendStatus(fiber.StatusInternalServerError)
	}
	cookie := fiber.Cookie{
		Name:     "jwt",
		Value:    token,
		Expires:  time.Now().Add(time.Hour * 24),
		HTTPOnly: true,
		Secure:   false,
		SameSite: "none",
	}
	c.Cookie(&cookie)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "success",
		Data:    nil,
	})
}

// User obtiene el usuario autenticado
//
// @Summary Obtener datos del usuario
// @Description Retorna los datos del usuario a partir del JWT en la cookie
// @Tag Auth
// @Produce json
// @Success 200 {object} models.User
// @Failure 401 {object} response.ResponseHTTP
// @Router /api/v1/user [get]
func (ac *AuthController) User(c *fiber.Ctx) error {
	cookie := c.Cookies("jwt")
	applyJWT := util.ApplyJWTStruct{
		JWT: &util.JWTStruct{},
	}
	idStr, _ := applyJWT.JWT.ParseJwt(cookie)
	id, _ := strconv.Atoi(idStr)
	var user models.User
	User, _ := ac.AuthService.GetById(&user, uint(id))
	return c.JSON(User)
}

// Logout cierra sesión del usuario
//
// @Summary Logout
// @Description Elimina la cookie JWT para cerrar sesión
// @Tag Auth
// @Produce json
// @Success 200 {object} response.ResponseHTTP
// @Router /api/v1/logout [post]
func (ac *AuthController) Logout(c *fiber.Ctx) error {
	cookie := fiber.Cookie{
		Name:     "jwt",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour),
		HTTPOnly: true,
	}
	c.Cookie(&cookie)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "success",
		Data:    nil,
	})
}

/*
UpdateInfo actualiza los datos del usuario

@Summary Actualizar perfil del usuario
@Description Modifica el nombre y correo electrónico del usuario autenticado
@Tag Auth
@Accept json
@Produce json
@Param input body dto.UpdateInfoRequest true "Nombres y correo del usuario"
@Success 200 {object} response.ResponseHTTP
@Failure 400 {object} response.ResponseHTTP
@Router /api/user [put]
*/
func (ac *AuthController) UpdateInfo(c *fiber.Ctx) error {
	var data dto.UpdateInfoRequest
	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	cookie := c.Cookies("jwt")
	applyJWT := util.ApplyJWTStruct{
		JWT: &util.JWTStruct{},
	}
	idStr, _ := applyJWT.JWT.ParseJwt(cookie)
	id, _ := strconv.Atoi(idStr)

	user := models.User{
		Id:        uint(id),
		FirstName: data.FirstName,
		LastName:  data.LastName,
		Email:     data.Email,
	}

	if err := ac.AuthService.PutUser(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "User Updated successfully",
		Data:    user,
	})
}

// UpdatePassword actualiza la contraseña del usuario
//
// @Summary Cambiar contraseña
// @Description Permite al usuario autenticado actualizar su contraseña
// @Tag Auth
// @Accept json
// @Produce json
// @Param input body dto.UpdatePasswordRequest true "Nueva contraseña"
// @Success 200 {object} response.ResponseHTTP
// @Failure 400 {object} response.ResponseHTTP
// @Router /api/v1/user/password [put]
func (ac *AuthController) UpdatePassword(c *fiber.Ctx) error {
	var data dto.UpdatePasswordRequest
	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	if data.Password != data.PasswordConfirm {
		c.Status(400)
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "password do not match",
			Data:    nil,
		})
	}
	cookie := c.Cookies("jwt")
	applyJWT := util.ApplyJWTStruct{
		JWT: &util.JWTStruct{},
	}
	idStr, _ := applyJWT.JWT.ParseJwt(cookie)
	id, _ := strconv.Atoi(idStr)
	user := models.User{
		Id: uint(id),
	}
	if err := ac.AuthService.SetPassword(&user, data.Password); err != nil {
		// return err
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	if err := ac.AuthService.PutPassword(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Password updated successfully",
		Data:    user,
	})
}
