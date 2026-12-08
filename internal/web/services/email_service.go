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

// EidosAccess es una solicitud de acceso de pruebas a Eidos, ya validada.
type EidosAccess struct {
	Nombre   string
	Empresa  string
	RUC      string
	Email    string
	Telefono string
	Licencia string
	Sistema  string
	Volumen  string
	Mensaje  string
}

// eidosRecipient es EIDOS_LEADS_EMAIL o, si está vacío, CONTACT_EMAIL.
func (s *EmailService) eidosRecipient() string {
	if s.config.EidosLeadsEmail != "" {
		return s.config.EidosLeadsEmail
	}
	return s.config.ContactEmail
}

func (s *EmailService) SendEidosAccess(r EidosAccess) error {
	if s.config.ResendAPIKey == "" {
		return fmt.Errorf("resend API key is missing")
	}
	to := s.eidosRecipient()
	if to == "" {
		return fmt.Errorf("eidos access recipient is missing")
	}

	_, err := s.client.Emails.Send(&resend.SendEmailRequest{
		From:    "Marro Labs <notificaciones@marrolabs.com>",
		To:      []string{to},
		Subject: fmt.Sprintf("Eidos: solicitud de acceso de %s", r.Empresa),
		Html:    eidosAccessHTML(r),
		ReplyTo: r.Email,
	})
	return err
}

// eidosAccessHTML arma el correo. Todo lo que escribe el visitante se escapa.
func eidosAccessHTML(r EidosAccess) string {
	or := func(v string) string {
		if v == "" {
			return "—"
		}
		return html.EscapeString(v)
	}
	var b strings.Builder
	b.WriteString("<p>Nueva solicitud de acceso de pruebas a Eidos.</p><table>")
	for _, row := range [][2]string{
		{"Nombre", r.Nombre}, {"Empresa", r.Empresa}, {"RUC", r.RUC}, {"Correo", r.Email},
		{"Teléfono", r.Telefono}, {"Licencia de interés", r.Licencia},
		{"Lenguaje o sistema", r.Sistema}, {"Volumen mensual estimado", r.Volumen},
	} {
		fmt.Fprintf(&b, "<tr><th align=\"left\">%s</th><td>%s</td></tr>", row[0], or(row[1]))
	}
	b.WriteString("</table><p><strong>Mensaje:</strong></p><p>")
	b.WriteString(strings.ReplaceAll(html.EscapeString(r.Mensaje), "\n", "<br>"))
	b.WriteString("</p>")
	return b.String()
}
