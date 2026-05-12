package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type Book struct {
	Title  string
	Price  string
	Rating string
}

// ScraperConfig encapsula as dependências para evitar estado global
type ScraperConfig struct {
	Client  *http.Client
	BaseURL string
}

func main() {
	log.Println("Iniciando Crawler Otimizado...")

	// 1. Contexto para Cancelamento Gracioso (Graceful Shutdown)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Intercepta sinais do S.O. (Ex: CTRL+C)
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Println("\nSinal recebido! Encerrando o crawler com segurança...")
		cancel()
	}()

	// 2. Client HTTP customizado (com TIMEOUT, essencial para produção)
	cfg := &ScraperConfig{
		Client: &http.Client{
			Timeout: 15 * time.Second, // Evita que a goroutine congele se o servidor falhar
		},
		BaseURL: "http://books.toscrape.com/catalogue/",
	}

	results, err := cfg.crawl(ctx)
	if err != nil {
		log.Fatalf("Erro fatal na execução: %v", err)
	}

	log.Printf("Coleta finalizada! %d livros extraídos com sucesso.\n", len(results))

	// Descomente abaixo para imprimir os resultados na tela (limitado a 5 para não poluir logs)
	/*
		for i, b := range results {
			if i >= 5 {
				break
			}
			fmt.Printf("Título: %s | Preço: %s | Avaliação: %s\n", b.Title, b.Price, b.Rating)
		}
	*/
}

func (cfg *ScraperConfig) crawl(ctx context.Context) ([]Book, error) {
	// REMOVIDO: Estado global `var results []Book`.
	// Agora as funções são puras e retornam o estado internamente.
	var allBooks []Book

	currentPage := "page-2.html" // Corrigido typo intencional de .htm para .html
	maxRetries := 3

	for currentPage != "" {
		// Checa se o contexto foi cancelado antes da próxima requisição
		select {
		case <-ctx.Done():
			log.Println("Crawler interrompido antes da conclusão total. Retornando dados parciais coletados...")
			return allBooks, nil
		default:
		}

		targetURL := cfg.BaseURL + currentPage
		fmt.Printf("Coletando: %s\n", currentPage)

		var doc *goquery.Document
		var err error

		// 3. Sistema de Retry com Backoff (Resiliência de Rede)
		for attempt := 1; attempt <= maxRetries; attempt++ {
			doc, err = cfg.fetchPage(ctx, targetURL)
			if err == nil {
				break // Sucesso
			}
			log.Printf("[Aviso] Erro ao buscar %s (tentativa %d/%d): %v", targetURL, attempt, maxRetries, err)
			time.Sleep(time.Duration(attempt) * time.Second) // Backoff linear/simples
		}

		if err != nil {
			// Se falhar após os retries, loga o erro mas continua para não perder os dados já coletados
			log.Printf("[Erro Crítico] Falha definitiva em %s, interrompendo loop.", targetURL)
			break
		}

		// Extrai livros da página atual
		books := cfg.parseBooks(doc)
		allBooks = append(allBooks, books...)

		// Define a próxima página
		currentPage = cfg.getNextPage(doc)

		// REMOVIDO: Bug grave do código original onde `if next == "" { parseBooks(doc) }`
		// estava duplicando a análise da última página do site.
	}

	return allBooks, nil
}

func (cfg *ScraperConfig) fetchPage(ctx context.Context, targetURL string) (*goquery.Document, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, err
	}

	// REMOVIDO: req.Header.Set("Accept-Encoding", "zstd")
	// Motivo: A biblioteca padrão de transporte HTTP do Go lida com gzip nativamente.
	// Forçar zstd sem decodificá-lo no body resultaria em falha de parse no DOM (arquivos binários).

	resp, err := cfg.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("código de status HTTP %d inesperado", resp.StatusCode)
	}

	// UTILIZADO: goquery ao invés de net/html puro.
	// Motivo: Muito mais eficiente, reduz overhead de CPU, previne vazamentos em recursões profundas (walk).
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha no parse do HTML: %w", err)
	}

	return doc, nil
}

func (cfg *ScraperConfig) parseBooks(doc *goquery.Document) []Book {
	var books []Book

	doc.Find("article.product_pod").Each(func(i int, s *goquery.Selection) {
		// Title
		title, _ := s.Find("h3 a").Attr("title")

		// Price
		price := strings.TrimSpace(s.Find(".price_color").Text())

		// Rating
		// O site usa a classe "<p class='star-rating Three'>"
		rating := ""
		if classAttr, exists := s.Find("p.star-rating").Attr("class"); exists {
			parts := strings.Split(classAttr, " ")
			if len(parts) > 1 {
				rating = parts[1] // Retorna "One", "Two", "Three" etc.
			}
		}

		books = append(books, Book{
			Title:  title,
			Price:  price,
			Rating: rating,
		})
	})

	return books
}

func (cfg *ScraperConfig) getNextPage(doc *goquery.Document) string {
	nextHref, exists := doc.Find("li.next a").Attr("href")
	if !exists {
		return "" // Última página atingida
	}

	// Como a URL pode vir relativa, apenas a retornamos para ser combinada na lógica principal
	return nextHref
}
