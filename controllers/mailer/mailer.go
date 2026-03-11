package mailer

import (
	"fmt"
	"net/smtp"
	"os"
)

// EmailConfig contiene los datos del servidor SMTP y del remitente
type EmailConfig struct {
	SMTPHost string
	SMTPPort string
	Username string
	Password string
}

// SendRegistrationEmail envía un correo con los datos del usuario registrado
func SendRegistrationEmail(config EmailConfig, toEmail, firstname, lastname, userPassword string) error {
	hostBack := os.Getenv("HOST_BACKEND") + os.Getenv("API_VER") + os.Getenv("API_KEYCLOAK") + "register"

	fmt.Println("HostBack: ", hostBack)
	from := config.Username
	to := []string{toEmail}

	subject := "Subject: Bienvenido a la plataforma\n"
	headers := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"

	body := fmt.Sprintf(`
		<html>
			<body style="margin: 0; padding: 40px; background: linear-gradient(135deg, #001f3f, #006666); font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; color: #2c3e50;">

				<div style="max-width: 500px; margin: 50px auto; background-color: #ffffff; border-radius: 10px; padding: 20px; box-shadow: 0 10px 30px rgba(0, 0, 0, 0.25);">

				<div style="text-align: center; margin-bottom: 25px;">
					<img src="https://cdn.prod.website-files.com/665808a736279fe440659b42/667b1722b33d27e3fa2324d2_footer-logo.png" alt="Logo Template Maker" width="120" style="margin-bottom: 10px;" />
					<h1 style="font-size: 24px; color: #34495e; margin: 0;">¡Bienvenido a Template Maker!</h1>
				</div>

				<p style="font-size: 15px; line-height: 1.6;">
					Estimado/a <strong>%s %s</strong>,
				</p>

				<p style="font-size: 15px; line-height: 1.6;">
					Nos complace darte la más cordial bienvenida a nuestra plataforma. Has sido invitado a formar parte de <strong>Template Maker</strong>, el lugar donde las ideas toman forma y la creatividad se convierte en acción.
				</p>

				<p style="font-size: 15px; line-height: 1.6;">
					Ya puedes comenzar a personalizar tus plantillas, automatizar tus procesos y explorar herramientas innovadoras que harán de tu experiencia algo extraordinario.
				</p>

				<div style="text-align: center; margin: 30px 0;">
					<a href="%s" target="_blank" style="background-color: #006666; color: #ffffff; padding: 12px 25px; text-decoration: none; border-radius: 6px; font-weight: bold; box-shadow: 0 4px 12px rgba(0, 0, 0, 0.2); transition: background 0.3s;">
					El primer paso es registrarte en Template Maker
					</a>
				</div>

				<p style="font-size: 14px; color: #7f8c8d;">
					Si tienes alguna duda o necesitas asistencia, no dudes en contactarnos. Estamos aquí para ayudarte en cada paso del camino.
				</p>

				<hr style="border: none; border-top: 1px solid #ecf0f1; margin: 30px 0;" />

				<p style="font-size: 11px; color: #95a5a6; text-align: center; margin-top: 30px;">
					© 2025 ShipEdge · Todos los derechos reservados
				</p>
				</div>
			</body>
		</html>
	`, toEmail, lastname, hostBack, userPassword)
	// `, firstname, lastname, userPassword)
	message := []byte(subject + headers + body)

	auth := smtp.PlainAuth("", config.Username, config.Password, config.SMTPHost)

	err := smtp.SendMail(config.SMTPHost+":"+config.SMTPPort, auth, from, to, message)
	if err != nil {
		return fmt.Errorf("error al enviar el correo: %w", err)
	}

	return nil
}
