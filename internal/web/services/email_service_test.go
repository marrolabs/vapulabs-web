package services

import (
	"strings"
	"testing"

	"github.com/nelsonmarro/vapulabs-web/config"
)

func TestContactHTMLEscapesVisitorInput(t *testing.T) {
	got := contactHTML("<b>Ana</b>", "a@example.com", "<img src=x>\nsegunda línea")
	if strings.Contains(got, "<b>") || strings.Contains(got, "<img") {
		t.Errorf("visitor HTML is not escaped: %s", got)
	}
	if !strings.Contains(got, "&lt;img src=x&gt;<br>segunda línea") {
		t.Errorf("line breaks are lost: %s", got)
	}
}

func TestSendContactFormRequiresConfiguration(t *testing.T) {
	for name, cfg := range map[string]*config.Config{
		"api key":   {ContactEmail: "a@example.com"},
		"recipient": {ResendAPIKey: "x"},
	} {
		err := NewEmailService(cfg).SendContactForm("Ana", "a@example.com", "Hola")
		if err == nil || !strings.Contains(strings.ToLower(err.Error()), name) {
			t.Errorf("missing %s: err = %v", name, err)
		}
	}
}

func TestEidosAccessHTMLEscapesVisitorInput(t *testing.T) {
	got := eidosAccessHTML(EidosAccess{Empresa: "<script>x</script>", Mensaje: "<img src=x>\notra", Email: "a@example.com"})
	if strings.Contains(got, "<script>") || strings.Contains(got, "<img") {
		t.Errorf("visitor HTML is not escaped: %s", got)
	}
	if !strings.Contains(got, "&lt;img src=x&gt;<br>otra") {
		t.Errorf("line breaks are lost: %s", got)
	}
	if !strings.Contains(got, "<td>—</td>") {
		t.Errorf("empty optional fields should show a dash: %s", got)
	}
}

func TestEidosRecipientFallsBackToContactEmail(t *testing.T) {
	tests := []struct {
		cfg  config.Config
		want string
	}{
		{config.Config{EidosLeadsEmail: "eidos@example.com", ContactEmail: "c@example.com"}, "eidos@example.com"},
		{config.Config{ContactEmail: "c@example.com"}, "c@example.com"},
	}
	for _, tt := range tests {
		if got := NewEmailService(&tt.cfg).eidosRecipient(); got != tt.want {
			t.Errorf("recipient = %q, want %q", got, tt.want)
		}
	}
}

func TestSendEidosAccessRequiresConfiguration(t *testing.T) {
	for name, cfg := range map[string]*config.Config{
		"api key":   {ContactEmail: "a@example.com"},
		"recipient": {ResendAPIKey: "x"},
	} {
		err := NewEmailService(cfg).SendEidosAccess(EidosAccess{Email: "a@example.com"})
		if err == nil || !strings.Contains(strings.ToLower(err.Error()), name) {
			t.Errorf("missing %s: err = %v", name, err)
		}
	}
}
