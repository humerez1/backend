package controllers

import (
	"fmt"
	"log"
	"templates/controllers/response"
	"templates/services"

	"github.com/gofiber/fiber/v2"
)

type MailController struct {
	MailService services.MailServiceInterface
}

func (ac *MailController) GetSendMailCtrl(c *fiber.Ctx) error {
	type Request struct {
		Email     string `json:"email"`
		Firstname string `json:"firstname"`
		Lastname  string `json:"lastname"`
		Password  string `json:"password"`
	}

	var req Request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).SendString("Datos inválidos")
	}

	fmt.Println(req)

	err := ac.MailService.SendRegistrationEmail(req.Email, req.Firstname, req.Lastname, req.Password)
	if err != nil {
		log.Println("Error al enviar correo:", err)
		return c.Status(500).SendString("Error al enviar el correo: " + err.Error())
	}

	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "success",
		Data:    "Correo enviado correctamente",
	})
	// return c.SendString("Correo enviado correctamente")
}
