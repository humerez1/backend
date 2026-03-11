package controllers

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"templates/controllers/response"
	"templates/models"
	"templates/services"
	"templates/util"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type KeycloakController struct {
	KeycloakService services.KeycloakServiceInterface
	AuthService     services.AuthServicesInterface
	UserService     services.UserService // ✅ este debe existir
}

func (kc *KeycloakController) HandleRegister(c *fiber.Ctx) error {
	// Generar un estado único para proteger contra ataques CSRF
	state := uuid.NewString()

	// Obtener variables de entorno necesarias
	keycloakURL := os.Getenv("KEYCLOAK_URL")
	realm := os.Getenv("KEYCLOAK_REALM")
	clientID := os.Getenv("KEYCLOAK_CLIENT_ID")

	// Validar que las variables estén configuradas
	if keycloakURL == "" || realm == "" || clientID == "" {
		return c.Status(fiber.StatusInternalServerError).SendString("Faltan variables de entorno para Keycloak")
	}

	// URL de redirección que debe estar registrada en Keycloak
	redirectURI := os.Getenv("URL_HOST_BACKEND")

	// Construir la URL de registro de Keycloak
	registerURL := fmt.Sprintf(
		"%srealms/%s/protocol/openid-connect/registrations?client_id=%s&response_type=code&scope=openid&redirect_uri=%s&state=%s",
		keycloakURL,
		realm,
		clientID,
		url.QueryEscape(redirectURI),
		state,
	)

	// Redirigir al usuario a la URL de registro de Keycloak
	return c.Redirect(registerURL, fiber.StatusTemporaryRedirect)
}

func (kc *KeycloakController) HandleLogin(c *fiber.Ctx) error {
	state := "random-state" // idealmente esto debería ser un valor único por sesión
	authURL, err := kc.KeycloakService.GetAuthURL(state)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Error al generar URL de autenticación: " + err.Error(),
			Data:    nil,
		})
	}

	return c.Redirect(authURL, fiber.StatusTemporaryRedirect)
}

func (kc *KeycloakController) HandleValidateToken(c *fiber.Ctx) error {
	tokenString := c.Cookies("id_token")

	fmt.Println("tokenString: ", tokenString)

	if tokenString == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Token no encontrado",
			Data:    nil,
		})
	}

	parsedToken, err := jwt.ParseWithClaims(tokenString, &jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte("my_secret_key"), nil
	})

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Failed to parse token: " + err.Error(),
			Data:    nil,
		})
	}

	if claims, ok := parsedToken.Claims.(*jwt.MapClaims); ok && parsedToken.Valid {
		fmt.Println("Claims:", *claims)
		return c.JSON(response.ResponseHTTP{
			Success: true,
			Message: "Token válido",
			Data:    claims,
		})
	} else {
		fmt.Println("Invalid token")
		return c.Status(fiber.StatusUnauthorized).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Token inválido",
			Data:    nil,
		})
	}
}

func (kc *KeycloakController) HandleLogout(c *fiber.Ctx) error {
	idToken := c.Cookies("id_token_hint")
	fmt.Println("id_token_hint: ", idToken)

	if idToken == "" {
		hostBack := os.Getenv("HOST_BACKEND")
		return c.Status(fiber.StatusBadRequest).Redirect(hostBack + "/login")
	}

	logoutURL, err := kc.KeycloakService.GetLogoutURL(idToken)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Error al generar URL de logout: " + err.Error(),
			Data:    nil,
		})
	}

	// Limpiar cookies
	kc.clearAuthCookies(c)
	fmt.Print("logoutURL: ", logoutURL)
	return c.Redirect(logoutURL, fiber.StatusTemporaryRedirect)
}

func (kc *KeycloakController) HandleCallback(c *fiber.Ctx) error {
	code := c.Query("code")
	if code == "" {
		return c.Status(fiber.StatusBadRequest).SendString("Missing code in callback || Código faltante en la devolución de llamada")
	}

	// Intercambiar código por token
	tokenData, err := kc.KeycloakService.ExchangeCodeForToken(code)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to exchange token: || Fallo al intercambiar el token Normal:/n" + err.Error())
	}

	// Verificar y parsear el token
	claims, err := kc.KeycloakService.VerifyAndParseToken(tokenData.IDToken)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to verify ID Token: || Fallo al verificar el token ID:\n" + err.Error())
	}

	// Extraer información del usuario
	email := claims["email"].(string)
	name := claims["name"].(string)
	username := claims["preferred_username"].(string)

	// Buscar o crear usuario
	var user models.User
	kc.AuthService.GetByEmail(&user, email)
	// fmt.Println("Status: ", user.Status)

	userPtr, err := kc.AuthService.GetByEmail(&user, email)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Error al buscar usuario: " + err.Error())
	}
	if userPtr == nil || userPtr.Id == 0 {
		// Crear nuevo usuario
		userCurrent := models.User{
			FirstName: name,
			LastName:  username,
			Email:     email,
			Status:    "active",
			Password:  "",
			RoleId:    1,
		}
		newUser, err := kc.AuthService.PostRegister(&userCurrent)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Error al registrar usuario: " + err.Error())
		}
		user = *newUser
	} else {
		fmt.Println(userPtr.Id)

		// Verificar estado del usuario
		if userPtr.Status == "inactive" || userPtr.Status == "blo" {
			fmt.Println(`return c.Redirect("http://google.com")`)
			// const redirectURL = hostFront+`auth/access`

			localhostFronte := os.Getenv("HOST_FRONTEND")

			if !strings.HasSuffix(localhostFronte, "/auth/access") {
				localhostFronte = strings.TrimRight(localhostFronte, "/") + "/auth/access"
			}

			return c.Redirect(localhostFronte)
		}

		userPtr.Status = "active"
		user = *userPtr
		/////
		//EN ESTA SECCION SE PODRIA COLOCAR UN ACTIVITY LOG QUE INGRESOS AL SISTEMA
		/////

		if _, err := kc.UserService.PutActiveUser(userPtr, uint(userPtr.Id)); err != nil {
			fmt.Println("Error: ", err.Error())
			return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
				Success: false,
				Message: err.Error(),
				Data:    nil,
			})
		}
	}

	// Generar JWT local
	applyJWT := util.ApplyJWTStruct{
		JWT: &util.JWTStruct{},
	}

	tokenCurrent, err := applyJWT.JWT.GenerateJwt(email)
	if err != nil {
		fmt.Println(err.Error())
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	fmt.Println(777777)

	// Establecer cookie
	cookie := fiber.Cookie{
		Name:     "id_token_hint",
		Value:    tokenData.AccessToken,
		Expires:  time.Now().Add(time.Hour * 24),
		HTTPOnly: true,
		Secure:   false,
		SameSite: "none",
	}
	c.Cookie(&cookie)

	// Redirigir al frontend
	var hostFront = os.Getenv("HOST_FRONTEND")
	if !strings.HasSuffix(hostFront, "/auth/login/?token=") {
		hostFront = strings.TrimRight(hostFront, "/") + "/auth/login/?token="
	}
	fmt.Println("HostFront : ", hostFront)

	return c.Redirect(hostFront+tokenCurrent, fiber.StatusTemporaryRedirect)
}

func (kc *KeycloakController) HandleKeycloakCreateUser(c *fiber.Ctx) error {
	var input models.CreateUserInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "JSON inválido: " + err.Error(),
			Data:    nil,
		})
	}

	// Crear usuario en Keycloak
	err := kc.KeycloakService.CreateUser(input)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Error al crear usuario en Keycloak: " + err.Error(),
			Data:    nil,
		})
	}

	// Enviar email de registro
	mailService := &services.MailService{}
	err = mailService.SendRegistrationEmail(input.Email, input.FirstName, input.LastName, input.Password)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Usuario creado pero no se pudo enviar el correo: " + err.Error(),
			Data:    nil,
		})
	}

	fmt.Println("func HandleKeycloakCreateUser(c *fiber.Ctx) error {")
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Usuario creado exitosamente",
		Data:    nil,
	})
}

func (kc *KeycloakController) clearAuthCookies(c *fiber.Ctx) {
	// Limpiar cookie jwt local
	c.Cookie(&fiber.Cookie{
		Name:     "jwt",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour),
		HTTPOnly: true,
		Secure:   false,
		SameSite: "none",
	})

	// Limpiar id_token_hint
	c.Cookie(&fiber.Cookie{
		Name:     "id_token_hint",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour),
		HTTPOnly: true,
		Secure:   false,
		SameSite: "none",
	})
}
