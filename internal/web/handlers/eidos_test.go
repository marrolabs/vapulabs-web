package handlers

import (
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nelsonmarro/vapulabs-web/internal/web/services"
)

type fakeAccessSender struct {
	err   error
	calls int
	got   services.EidosAccess
}

func (f *fakeAccessSender) SendEidosAccess(r services.EidosAccess) error {
	f.calls++
	f.got = r
	return f.err
}

func accessBody(over map[string]string) string {
	fields := map[string]string{
		"nombre": "Ana", "empresa": "Sistemas SA", "ruc": "0999999999001", "email": "ana@example.com",
		"licencia": "Inicio", "mensaje": "Hola",
	}
	for k, v := range over {
		fields[k] = v
	}
	var parts []string
	for k, v := range fields {
		parts = append(parts, `"`+k+`":"`+v+`"`)
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func TestEidosHandler_HandleAccess(t *testing.T) {
	const (
		sent        = "Solicitud recibida"
		sendFailure = "No pudimos enviar tu solicitud"
	)

	tests := []struct {
		name       string
		body       string
		sendErr    error
		wantStatus int
		wantBody   string
		wantCalls  int
	}{
		{"sends the request", accessBody(nil), nil, 200, sent, 1},
		{"trims the fields", accessBody(map[string]string{"ruc": " 0999999999001 ", "email": " ana@example.com "}), nil, 200, sent, 1},
		{"reports a failed send", accessBody(nil), errors.New("secreto interno"), 200, sendFailure, 1},
		{"rejects a missing company", accessBody(map[string]string{"empresa": "  "}), nil, 200, "campos obligatorios", 0},
		{"rejects a short RUC", accessBody(map[string]string{"ruc": "099999999001"}), nil, 200, "13 dígitos", 0},
		{"rejects a RUC without 001", accessBody(map[string]string{"ruc": "0999999999002"}), nil, 200, "13 dígitos", 0},
		{"rejects a RUC with letters", accessBody(map[string]string{"ruc": "09999999a9001"}), nil, 200, "13 dígitos", 0},
		{"rejects an invalid email", accessBody(map[string]string{"email": "ana"}), nil, 200, "correo no parece válido", 0},
		{"rejects an unknown license", accessBody(map[string]string{"licencia": "Gratis total"}), nil, 200, "Elige una de las licencias", 0},
		{"rejects a long optional field", accessBody(map[string]string{"sistema": strings.Repeat("a", 121)}), nil, 200, "demasiado largo", 0},
		{"rejects an oversized message", accessBody(map[string]string{"mensaje": strings.Repeat("a", 3001)}), nil, 200, "demasiado largo", 0},
		{"rejects bad JSON", `{invalid`, nil, 400, "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sender := &fakeAccessSender{err: tt.sendErr}
			h := NewEidosHandler(sender, log.New(io.Discard, "", 0))
			req := httptest.NewRequest(http.MethodPost, "/productos/eidos/acceso", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			h.HandleAccess(rr, req)

			body := rr.Body.String()
			if rr.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rr.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && !strings.Contains(body, tt.wantBody) {
				t.Errorf("body does not contain %q:\n%s", tt.wantBody, body)
			}
			if sender.calls != tt.wantCalls {
				t.Errorf("send calls = %d, want %d", sender.calls, tt.wantCalls)
			}
			if strings.Contains(body, "secreto interno") {
				t.Error("internal error leaked to the visitor")
			}
		})
	}
}

func TestEidosHandler_SendsTrimmedFields(t *testing.T) {
	sender := &fakeAccessSender{}
	h := NewEidosHandler(sender, log.New(io.Discard, "", 0))
	req := httptest.NewRequest(http.MethodPost, "/productos/eidos/acceso", strings.NewReader(accessBody(map[string]string{"empresa": " Sistemas SA ", "volumen": "800"})))
	req.Header.Set("Content-Type", "application/json")
	h.HandleAccess(httptest.NewRecorder(), req)

	if sender.got.Empresa != "Sistemas SA" || sender.got.Volumen != "800" || sender.got.RUC != "0999999999001" {
		t.Errorf("sent = %+v", sender.got)
	}
}

func TestEidosHandler_ServePage(t *testing.T) {
	h := NewEidosHandler(&fakeAccessSender{}, log.New(io.Discard, "", 0))
	rr := httptest.NewRecorder()
	h.ServePage(rr, httptest.NewRequest(http.MethodGet, "/productos/eidos", nil))

	body := rr.Body.String()
	for _, want := range []string{"API de facturación electrónica SRI", "https://api.eidos.marrolabs.com/v1/invoices", "$360", "soporte@marrolabs.com", `id="acceso"`} {
		if !strings.Contains(body, want) {
			t.Errorf("page does not contain %q", want)
		}
	}
}
