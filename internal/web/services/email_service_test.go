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
