package http

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/ferreirag/in8-scraper/internal/application"
)

type Handler struct {
	service *application.ProductService
}

func NewHandler(service *application.ProductService) *Handler {
	return &Handler{service: service}
}

// GetLaptopsHandler responde a requisição REST com o JSON ordenado de laptops Lenovo
func (h *Handler) GetLaptopsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	products, err := h.service.GetLenovoLaptops()
	if err != nil {
		log.Printf("Erro na raspagem: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Erro interno ao raspar os dados"})
		return
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(products); err != nil {
		log.Printf("Erro ao encodar JSON: %v", err)
	}
}

// SetupRoutes configura o mux padrão do Go 1.22+ com method-based routing
func SetupRoutes(service *application.ProductService) *http.ServeMux {
	mux := http.NewServeMux()
	handler := NewHandler(service)

	// Utilização do roteamento nativo do Go 1.22+
	mux.HandleFunc("GET /api/laptops", handler.GetLaptopsHandler)
	return mux
}
