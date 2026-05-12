package domain

// Product representa o notebook extraído do site
type Product struct {
	Name        string  `json:"nome"`
	Price       float64 `json:"preco"`
	Description string  `json:"descricao"`
	Rating      int     `json:"avaliacao"`
	Reviews     int     `json:"reviews"`
	URL         string  `json:"link"`
}

// Scraper define o contrato da infraestrutura responsável pela extração dos dados
type Scraper interface {
	FetchProducts() ([]Product, error)
}
