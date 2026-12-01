package services

import (
	"fmt"
	"html"
	"strings"

	"github.com/nelsonmarro/vapulabs-web/config"
	"github.com/resend/resend-go/v2"
)

type EmailService struct {
	client *resend.Client
	config *config.Config
}

func NewEmailService(cfg *config.Config) *EmailService {
	client := resend.NewClient(cfg.ResendAPIKey)
	return &EmailService{
		client: client,
		config: cfg,
	}
}

func (s *EmailService) SendContactForm(name, email, message string) error {
	if s.config.ResendAPIKey == "" {
		return fmt.Errorf("resend API key is missing")
	}
	if s.config.ContactEmail == "" {
		return fmt.Errorf("contact email recipient is missing")
	}

	params := &resend.SendEmailRequest{
		From:    "Marro Labs <notificaciones@marrolabs.com>",
		To:      []string{s.config.ContactEmail},
		Subject: fmt.Sprintf("Nuevo Mensaje de Contacto de %s", name),
		Html:    contactHTML(name, email, message),
		ReplyTo: email,
	}

	_, err := s.client.Emails.Send(params)
	return err
}

// contactHTML builds the email body. Visitor input is escaped.
func contactHTML(name, email, message string) string {
	return fmt.Sprintf(`
		<p><strong>Nombre:</strong> %s</p>
		<p><strong>Email:</strong> %s</p>
		<p><strong>Mensaje:</strong></p>
		<p>%s</p>
	`, html.EscapeString(name), html.EscapeString(email),
		strings.ReplaceAll(html.EscapeString(message), "\n", "<br>"))
}
