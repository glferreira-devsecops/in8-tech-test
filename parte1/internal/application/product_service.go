package application

import (
	"sort"
	"strings"

	"github.com/ferreirag/in8-scraper/internal/domain"
)

// ProductService coordena a lógica de aplicação
type ProductService struct {
	scraper domain.Scraper
}

// NewProductService cria uma nova instância de ProductService via injeção de dependência
func NewProductService(scraper domain.Scraper) *ProductService {
	return &ProductService{scraper: scraper}
}

// GetLenovoLaptops busca produtos na infraestrutura, filtra pela marca Lenovo e ordena por preço crescente
func (s *ProductService) GetLenovoLaptops() ([]domain.Product, error) {
	products, err := s.scraper.FetchProducts()
	if err != nil {
		return nil, err
	}

	lenovoLaptops := make([]domain.Product, 0)

	// Filtragem
	for _, p := range products {
		nameLower := strings.ToLower(p.Name)
		descLower := strings.ToLower(p.Description)

		if strings.Contains(nameLower, "lenovo") || strings.Contains(descLower, "lenovo") {
			lenovoLaptops = append(lenovoLaptops, p)
		}
	}

	// Ordenação do mais barato para o mais caro
	sort.Slice(lenovoLaptops, func(i, j int) bool {
		return lenovoLaptops[i].Price < lenovoLaptops[j].Price
	})

	return lenovoLaptops, nil
}
