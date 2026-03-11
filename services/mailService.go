package services

import (
	"os"
	"templates/controllers/mailer"
)

type MailsOptions struct {
	Page      int
	Limit     int
	Search    string
	Name      string
	SortBy    string
	SortOrder string
}

type MailServiceInterface interface {
	SendRegistrationEmail(email, firstname, lastname, password string) error
}

type MailService struct{}

func (ms *MailService) SendRegistrationEmail(email, firstname, lastname, password string) error {
	config := mailer.EmailConfig{
		SMTPHost: os.Getenv("EMAIL_SMTP_HOST"), //"smtp.gmail.com",
		SMTPPort: os.Getenv("EMAIL_SMTP_PORT"), //587,
		Username: os.Getenv("EMAIL_USER"),
		Password: os.Getenv("EMAIL_PASS"),
	}

	return mailer.SendRegistrationEmail(config, email, firstname, lastname, password)
}
