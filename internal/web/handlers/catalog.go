package handlers

import (
	"net/http"

	"github.com/nelsonmarro/vapulabs-web/templates/pages"
)

// CatalogHandler serves the products and projects listing pages.
type CatalogHandler struct{}

func NewCatalogHandler() *CatalogHandler {
	return &CatalogHandler{}
}

func (h *CatalogHandler) ServeProducts(w http.ResponseWriter, r *http.Request) {
	_ = pages.ProductsPage().Render(r.Context(), w)
}

func (h *CatalogHandler) ServeProjects(w http.ResponseWriter, r *http.Request) {
	_ = pages.ProjectsPage().Render(r.Context(), w)
}
