package handlers

import (
	"log"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/nelsonmarro/vapulabs-web/internal/web/services"
	"github.com/nelsonmarro/vapulabs-web/templates/components/contact"
	"github.com/starfederation/datastar-go/datastar"
)

const (
	maxContactBody    = 64 << 10
	maxContactName    = 120
	maxContactMessage = 5000
)

type ContactHandler struct {
	emailSender services.EmailSender
	errorLog    *log.Logger
}

func NewContactHandler(emailSender services.EmailSender, errorLog *log.Logger) *ContactHandler {
	return &ContactHandler{
		emailSender: emailSender,
		errorLog:    errorLog,
	}
}

type ContactFormSignals struct {
	Nombre  string `json:"nombre"`
	Email   string `json:"email"`
	Mensaje string `json:"mensaje"`
}

// validate trims the fields and returns the problem to show, or "" if valid.
func (s *ContactFormSignals) validate() string {
	s.Nombre = strings.TrimSpace(s.Nombre)
	s.Email = strings.TrimSpace(s.Email)
	s.Mensaje = strings.TrimSpace(s.Mensaje)

	if s.Nombre == "" || s.Email == "" || s.Mensaje == "" {
		return "Completa tu nombre, tu correo y tu mensaje."
	}
	if addr, err := mail.ParseAddress(s.Email); err != nil || addr.Address != s.Email {
		return "Ese correo no parece válido. Revísalo para que podamos responderte."
	}
	if utf8.RuneCountInString(s.Nombre) > maxContactName || utf8.RuneCountInString(s.Mensaje) > maxContactMessage {
		return "El texto es demasiado largo. Resúmelo o escríbenos por WhatsApp."
	}
	return ""
}

func (h *ContactHandler) HandleSubmit(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxContactBody)

	signals := &ContactFormSignals{}
	if err := datastar.ReadSignals(r, signals); err != nil {
		http.Error(w, "solicitud inválida", http.StatusBadRequest)
		return
	}

	problem := signals.validate()
	if problem == "" {
		if err := h.emailSender.SendContactForm(signals.Nombre, signals.Email, signals.Mensaje); err != nil {
			h.errorLog.Printf("Error sending email: %v", err)
			problem = "No pudimos enviar tu mensaje. Inténtalo de nuevo o escríbenos por WhatsApp."
		}
	}

	sse := datastar.NewSSE(w, r)
	var err error
	if problem != "" {
		// Solo se actualiza el aviso: el visitante conserva lo que escribió.
		err = sse.PatchElementTempl(contact.ContactError(problem))
	} else {
		err = sse.PatchElementTempl(contact.ContactSuccess(), datastar.WithSelectorID("contact-form-content"))
	}
	if err != nil {
		h.errorLog.Printf("Error rendering contact response: %v", err)
	}
}

func (h *ContactHandler) ServeForm(w http.ResponseWriter, r *http.Request) {
	sse := datastar.NewSSE(w, r)
	sse.ExecuteScript("window.location.reload()")
}
