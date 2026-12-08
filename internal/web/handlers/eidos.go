package handlers

import (
	"log"
	"net/http"
	"net/mail"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/nelsonmarro/vapulabs-web/internal/web/services"
	"github.com/nelsonmarro/vapulabs-web/templates/components/eidos"
	"github.com/nelsonmarro/vapulabs-web/templates/pages"
	"github.com/starfederation/datastar-go/datastar"
)

const (
	maxAccessShort   = 120
	maxAccessMessage = 3000
)

// EidosHandler sirve la página de Eidos y recibe las solicitudes de acceso de pruebas.
type EidosHandler struct {
	sender   services.AccessRequestSender
	errorLog *log.Logger
}

func NewEidosHandler(sender services.AccessRequestSender, errorLog *log.Logger) *EidosHandler {
	return &EidosHandler{sender: sender, errorLog: errorLog}
}

func (h *EidosHandler) ServePage(w http.ResponseWriter, r *http.Request) {
	_ = pages.EidosPage().Render(r.Context(), w)
}

// AccessSignals son los campos del formulario «Solicitar acceso de pruebas».
type AccessSignals struct {
	Nombre   string `json:"nombre"`
	Empresa  string `json:"empresa"`
	RUC      string `json:"ruc"`
	Email    string `json:"email"`
	Telefono string `json:"telefono"`
	Licencia string `json:"licencia"`
	Sistema  string `json:"sistema"`
	Volumen  string `json:"volumen"`
	Mensaje  string `json:"mensaje"`
}

// validate recorta los campos y devuelve el problema a mostrar, o "" si todo está bien.
func (s *AccessSignals) validate() string {
	for _, f := range []*string{&s.Nombre, &s.Empresa, &s.RUC, &s.Email, &s.Telefono, &s.Licencia, &s.Sistema, &s.Volumen, &s.Mensaje} {
		*f = strings.TrimSpace(*f)
	}

	if s.Nombre == "" || s.Empresa == "" || s.RUC == "" || s.Email == "" || s.Licencia == "" || s.Mensaje == "" {
		return "Completa los campos obligatorios: nombre, empresa, RUC, correo, licencia y mensaje."
	}
	if !validRUC(s.RUC) {
		return "El RUC tiene 13 dígitos y termina en 001. Revísalo."
	}
	if addr, err := mail.ParseAddress(s.Email); err != nil || addr.Address != s.Email {
		return "Ese correo no parece válido. Revísalo para que podamos responderte."
	}
	if !slices.Contains(eidos.LicenseNames(), s.Licencia) {
		return "Elige una de las licencias de la lista."
	}
	for _, f := range []string{s.Nombre, s.Empresa, s.Telefono, s.Sistema, s.Volumen} {
		if utf8.RuneCountInString(f) > maxAccessShort {
			return "Uno de los campos es demasiado largo. Resúmelo."
		}
	}
	if utf8.RuneCountInString(s.Mensaje) > maxAccessMessage {
		return "El mensaje es demasiado largo. Resúmelo."
	}
	return ""
}

// validRUC comprueba la forma del RUC: 13 dígitos que terminan en 001.
func validRUC(ruc string) bool {
	if len(ruc) != 13 || !strings.HasSuffix(ruc, "001") {
		return false
	}
	for _, c := range ruc {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func (h *EidosHandler) HandleAccess(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxContactBody)

	s := &AccessSignals{}
	if err := datastar.ReadSignals(r, s); err != nil {
		http.Error(w, "solicitud inválida", http.StatusBadRequest)
		return
	}

	problem := s.validate()
	if problem == "" {
		err := h.sender.SendEidosAccess(services.EidosAccess{
			Nombre: s.Nombre, Empresa: s.Empresa, RUC: s.RUC, Email: s.Email, Telefono: s.Telefono,
			Licencia: s.Licencia, Sistema: s.Sistema, Volumen: s.Volumen, Mensaje: s.Mensaje,
		})
		if err != nil {
			h.errorLog.Printf("Error sending Eidos access request: %v", err)
			problem = "No pudimos enviar tu solicitud. Inténtalo de nuevo o escríbenos a soporte@marrolabs.com."
		}
	}

	sse := datastar.NewSSE(w, r)
	var err error
	if problem != "" {
		// Solo se actualiza el aviso: el visitante conserva lo que escribió.
		err = sse.PatchElementTempl(eidos.AccessError(problem))
	} else {
		err = sse.PatchElementTempl(eidos.AccessSent(), datastar.WithSelectorID("acceso-form"))
	}
	if err != nil {
		h.errorLog.Printf("Error rendering Eidos access response: %v", err)
	}
}
