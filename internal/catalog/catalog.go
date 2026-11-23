// Package catalog holds the products and delivered projects shown on the site.
// Adding a product or project means appending an entry to the lists below.
package catalog

// Feature is a short benefit with an optional explanation.
type Feature struct {
	Title string
	Text  string
}

// Product is software Marro Labs builds and sells.
type Product struct {
	Slug        string
	Name        string
	Category    string
	Headline    string
	Summary     string
	Market      string
	Image       string
	ImageAlt    string
	Features    []Feature
	PriceFrom   string
	PricePeriod string
	TrialDays   int
	DetailURL   string
	TrialURL    string
}

// Project is work delivered for a client.
type Project struct {
	Slug     string
	Client   string
	Title    string
	Kind     string
	Summary  string
	Built    []string
	Stack    []string
	Images   []Image
	Status   string
	URL      string
}

// Image is a screenshot with its alt text.
type Image struct {
	Src string
	Alt string
}

var Products = []Product{
	{
		Slug:     "verith",
		Name:     "Verith",
		Category: "Contabilidad y facturación electrónica",
		Headline: "Verith: tu contabilidad y facturación SRI, en tu propio equipo.",
		Summary:  "Para pequeños negocios de Ecuador que quieren dejar las hojas de cálculo y cumplir con el SRI sin depender de la nube.",
		Market:   "Ecuador · SRI",
		Image:    "/static/img/accountableholo/pestana_summary_modo_obscuro.png",
		ImageAlt: "Panel principal de Verith con ingresos, gastos y control de presupuestos",
		Features: []Feature{
			{Title: "Facturación electrónica ilimitada", Text: "Facturas, notas de crédito y retenciones autorizadas por el SRI."},
			{Title: "Caja, bancos e inventario en un solo lugar", Text: "Varias cuentas, conciliación bancaria e inventario con Kardex a costo promedio."},
			{Title: "Tus datos se quedan contigo", Text: "Base de datos local en tu equipo, sin depender de internet."},
			{Title: "Reportes para tu contador", Text: "Exporta a PDF o Excel en segundos."},
		},
		PriceFrom:   "$9,99",
		PricePeriod: "/ mes, desde",
		TrialDays:   15,
		DetailURL:   "/products/verith",
		TrialURL:    "/products/verith/download",
	},
}

var Projects = []Project{
	{
		Slug:    "borisaoblois",
		Client:  "BorisaoBlois",
		Title:   "Wiki oficial y comunidad para BorisaoBlois.",
		Kind:    "Plataforma web · Wiki · Comunidad",
		Summary: "Diseñamos y desarrollamos la landing y la wiki de los universos animados que el YouTuber BorisaoBlois cuenta en su canal: Colosos, Capitán de Galeón y Ellos Llegaron. Un espacio para que su audiencia explore cada historia y participe.",
		Built: []string{
			"Wiki con fichas de criaturas, personajes y universos",
			"Buscador instantáneo que tolera errores de escritura",
			"Panel propio para publicar contenido sin programar",
			"Comunidad con votaciones semanales y duelos entre criaturas",
		},
		Stack: []string{"Next.js", "PostgreSQL", "Panel de contenidos"},
		Images: []Image{
			{Src: "/static/img/portfolio/boris-landing.webp", Alt: "Portada del sitio de BorisaoBlois: «Explora la inmensidad de mis universos»"},
			{Src: "/static/img/portfolio/boris-wiki.webp", Alt: "Ficha de la wiki: The Bloop Ojo Solo, con medidas, nivel de amenaza y menú de universos"},
		},
		Status: "Lanzamiento próximo",
	},
}
