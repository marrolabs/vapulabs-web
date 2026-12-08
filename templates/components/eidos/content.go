// Package eidos presenta Eidos, la API de facturación electrónica del SRI.
// Los precios, plazos y enlaces vienen del equipo de Eidos (2026-12-08).
package eidos

import "strings"

const (
	DocsURL       = "https://docs.eidos.marrolabs.com/"
	QuickstartURL = "https://docs.eidos.marrolabs.com/inicio-rapido/"
	ReferenceURL  = "https://docs.eidos.marrolabs.com/referencia/"
	TermsURL      = "https://docs.eidos.marrolabs.com/legal/terminos/"
	PrivacyURL    = "https://docs.eidos.marrolabs.com/legal/privacidad/"
	DPAURL        = "https://docs.eidos.marrolabs.com/legal/encargo-de-tratamiento/"
	SupportEmail  = "soporte@marrolabs.com"
	PageURL       = "/productos/eidos"
)

// Receipt es un tipo de comprobante con su código en las tablas del SRI.
type Receipt struct {
	Code string
	Name string
}

var Receipts = []Receipt{
	{"01", "Factura"},
	{"03", "Liquidación de compra"},
	{"04", "Nota de crédito"},
	{"05", "Nota de débito"},
	{"06", "Guía de remisión"},
	{"07", "Comprobante de retención"},
}

type Feature struct {
	Title string
	Text  string
}

var Features = []Feature{
	{"Tu firma, custodiada aparte", "El archivo .p12 se guarda cifrado en un servicio aislado. La API pública nunca lo ve."},
	{"Webhooks firmados", "Cada cambio de estado llega a tu sistema: autorizado, rechazado o necesita atención. Verifica cada aviso con la cabecera Eidos-Signature (HMAC-SHA256)."},
	{"RIDE, XML y correo al comprador", "RIDE en PDF con el logo del emisor y XML autorizado. El correo al comprador sale de tu propio SMTP, con contraseña u OAuth2 de Gmail y Microsoft 365."},
	{"Resiste las caídas del SRI", "Claves de idempotencia para no duplicar comprobantes y reintentos automáticos cuando el SRI no responde."},
	{"Pruebas sin riesgo", "Un ambiente de pruebas separado, conectado al ambiente de pruebas del SRI. Cambias a producción cuando estés listo."},
	{"Varios RUC en una cuenta", "Registra varios emisores y puntos de emisión. Especificación OpenAPI 3.1 y 3.0 y catálogos del SRI (países, retenciones) para tu integración."},
}

// License es una licencia anual de Eidos.
type License struct {
	Name   string
	Price  string
	Period string
	RUCs   string
	Quota  string
}

var Licenses = []License{
	{Name: "Pruebas", Price: "Gratis", RUCs: "Ilimitados", Quota: "Ilimitados, solo en pruebas"},
	{Name: "Inicio", Price: "$120", Period: "/ año", RUCs: "1", Quota: "3.000"},
	{Name: "Profesional", Price: "$360", Period: "/ año", RUCs: "5", Quota: "15.000"},
	{Name: "Integrador", Price: "$900", Period: "/ año", RUCs: "25", Quota: "60.000"},
	{Name: "A medida", Price: "Cotización", RUCs: "Más de 25", Quota: "Más de 60.000"},
}

// LicenseNames son las opciones válidas del formulario.
func LicenseNames() []string {
	names := make([]string, len(Licenses))
	for i, l := range Licenses {
		names[i] = l.Name
	}
	return names
}

type QA struct {
	Q string
	A string
}

var FAQ = []QA{
	{"¿Qué cuenta como comprobante?", "Cada comprobante que el SRI autoriza en el ambiente de producción. Los rechazados y los emitidos en el ambiente de pruebas no cuentan."},
	{"¿Puedo probar gratis?", "Sí. La licencia Pruebas es gratuita, con RUC y comprobantes ilimitados en el ambiente de pruebas del SRI. Solicita el acceso con el formulario y te creamos la cuenta."},
	{"¿Qué pasa si me paso del cupo?", "Nunca cortamos la emisión. Te avisamos al llegar al 80 % y al 100 % del cupo. El excedente se cubre con paquetes de 1.000 comprobantes a $15 o se suma a la renovación."},
	{"¿La firma electrónica está incluida?", "No. Usas la firma electrónica (.p12) de cada emisor. Eidos la guarda cifrada en un servicio aislado y solo la usa para firmar sus comprobantes."},
	{"¿Cómo se paga?", "Por ahora, por transferencia bancaria: te enviamos una proforma con los datos de pago. Próximamente podrás pagar con tarjeta. Los precios son anuales, en dólares, más IVA."},
	{"¿Qué pasa cuando vence la licencia?", "Te avisamos 30, 7 y 1 días antes. Después del vencimiento tienes 15 días de gracia para renovar."},
}

// Token es un trozo de una línea de código con su color.
type Token struct {
	Text string
	Kind string // "cmd", "flag", "key", "str" o "" (texto normal)
}

// Valores ficticios. El equipo de Eidos validó este cuerpo con dry_run (2026-12-08).
var requestLines = []string{
	`curl -X POST "https://api.eidos.marrolabs.com/v1/invoices" \`,
	`  -H "Authorization: Bearer eid_test_…" \`,
	`  -H "Idempotency-Key: pedido-1001" \`,
	`  -H "Content-Type: application/json" \`,
	`  -d '{`,
	`    "issuer_id": "iss_…",`,
	`    "emission_point": { "establishment": "001", "point": "001" },`,
	`    "buyer": {`,
	`      "id_type": "final_consumer", "id": "9999999999999",`,
	`      "name": "CONSUMIDOR FINAL"`,
	`    },`,
	`    "items": [{`,
	`      "code": "PRB-001", "description": "Servicio de prueba",`,
	`      "quantity": "2", "unit_price": "0.50", "discount": "0.00",`,
	`      "tax_rate": 15`,
	`    }],`,
	`    "payments": [{ "method": "01", "amount": "1.15" }]`,
	`  }'`,
}

// RequestCode devuelve la petición de ejemplo, línea por línea, ya coloreada.
func RequestCode() [][]Token {
	out := make([][]Token, len(requestLines))
	for i, l := range requestLines {
		out[i] = tokenize(l)
	}
	return out
}

// tokenize marca cadenas, claves JSON, opciones de curl y el comando.
func tokenize(line string) []Token {
	var out []Token
	plain := func(s string) {
		if s == "" {
			return
		}
		if n := len(out); n > 0 && out[n-1].Kind == "" {
			out[n-1].Text += s
			return
		}
		out = append(out, Token{Text: s})
	}
	for len(line) > 0 {
		switch {
		case strings.HasPrefix(line, "curl"):
			out = append(out, Token{"curl", "cmd"})
			line = line[4:]
		case len(line) >= 2 && line[0] == '-' && (line[1] == 'X' || line[1] == 'H' || line[1] == 'd'):
			out = append(out, Token{line[:2], "flag"})
			line = line[2:]
		case line[0] == '"':
			end := strings.IndexByte(line[1:], '"')
			if end < 0 {
				plain(line)
				return out
			}
			s := line[:end+2]
			line = line[end+2:]
			kind := "str"
			if strings.HasPrefix(line, ":") {
				kind = "key"
			}
			out = append(out, Token{s, kind})
		default:
			next := strings.IndexAny(line[1:], `"-c`)
			if next < 0 {
				plain(line)
				return out
			}
			plain(line[:next+1])
			line = line[next+1:]
		}
	}
	return out
}

// Step es un paso del recorrido de un comprobante después de la petición.
type Step struct {
	Code string
	Text string
}

var Steps = []Step{
	{"202 · pending", "Recibida y numerada: 001-001-000000001."},
	{"sent", "Firmada con tu .p12 y enviada al SRI."},
	{"authorized", "Autorizada, con su clave de acceso de 49 dígitos. RIDE y XML listos."},
	{"receipt.authorized", "Tu sistema recibe el aviso firmado."},
}
