package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ferreirag/in8-scraper/internal/application"
	appHttp "github.com/ferreirag/in8-scraper/internal/infrastructure/http"
	"github.com/ferreirag/in8-scraper/internal/infrastructure/scraper"
)

func main() {
	log.Println("Inicializando In8 Scraper API (Nível Sênior)...")

	// 1. Setup Infra Layer
	baseURL := "https://webscraper.io/test-sites/e-commerce/static/computers/laptops"
	tlsScraper, err := scraper.NewTLSScraper(baseURL)
	if err != nil {
		log.Fatalf("Falha crítica ao instanciar TLS Scraper: %v", err)
	}

	// 2. Setup App Layer
	productService := application.NewProductService(tlsScraper)

	// 3. Setup Presentation Layer
	mux := appHttp.SetupRoutes(productService)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	// 4. Graceful Shutdown
	go func() {
		log.Printf("API rodando na porta :%s - Acesse http://localhost:%s/api/laptops", port, port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Erro no servidor: %v", err)
		}
	}()

	// Espera sinais do SO
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Sinal recebido, encerrando servidor graciosamente...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Forçando encerramento: %v", err)
	}

	log.Println("Servidor finalizado com sucesso.")
}
