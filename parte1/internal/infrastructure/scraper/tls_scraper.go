package scraper

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	http "github.com/bogdanfinn/fhttp"
	tls_client "github.com/bogdanfinn/tls-client"
	"github.com/bogdanfinn/tls-client/profiles"
	"github.com/ferreirag/in8-scraper/internal/domain"
)

// TLSScraper implementa domain.Scraper utilizando cliente HTTP com assinatura TLS forjada (JA3 Spoofing)
type TLSScraper struct {
	baseURL string
	client  tls_client.HttpClient
}

// NewTLSScraper inicializa o scraper simulando a assinatura exata do Chrome 120
func NewTLSScraper(baseURL string) (*TLSScraper, error) {
	options := []tls_client.HttpClientOption{
		tls_client.WithTimeoutSeconds(30),
		tls_client.WithClientProfile(profiles.Chrome_120),
		// Evitar redirect automático para não perdermos contexto se a página redirecionar
		tls_client.WithNotFollowRedirects(),
	}

	client, err := tls_client.NewHttpClient(tls_client.NewLogger(), options...)
	if err != nil {
		return nil, fmt.Errorf("falha ao inicializar o cliente TLS: %w", err)
	}

	return &TLSScraper{
		baseURL: baseURL,
		client:  client,
	}, nil
}

func (s *TLSScraper) FetchProducts() ([]domain.Product, error) {
	var allProducts []domain.Product
	currentPageURL := s.baseURL

	for currentPageURL != "" {
		next, err := func(urlStr string) (string, error) {
			req, err := http.NewRequest(http.MethodGet, urlStr, nil)
			if err != nil {
				return "", fmt.Errorf("erro ao criar requisição para %s: %w", urlStr, err)
			}

			// Spoofing de headers do Chrome
			req.Header.Set("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8")
			req.Header.Set("accept-language", "en-US,en;q=0.9,pt-BR;q=0.8,pt;q=0.7")
			req.Header.Set("sec-ch-ua", `"Not_A Brand";v="8", "Chromium";v="120", "Google Chrome";v="120"`)
			req.Header.Set("sec-ch-ua-mobile", "?0")
			req.Header.Set("sec-ch-ua-platform", `"macOS"`)
			req.Header.Set("sec-fetch-dest", "document")
			req.Header.Set("sec-fetch-mode", "navigate")
			req.Header.Set("sec-fetch-site", "none")
			req.Header.Set("sec-fetch-user", "?1")
			req.Header.Set("upgrade-insecure-requests", "1")
			req.Header.Set("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

			resp, err := s.client.Do(req)
			if err != nil {
				return "", fmt.Errorf("erro ao executar requisição: %w", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusFound {
				return "", fmt.Errorf("status HTTP inesperado: %d na URL %s", resp.StatusCode, urlStr)
			}

			doc, err := goquery.NewDocumentFromReader(resp.Body)
			if err != nil {
				return "", fmt.Errorf("erro ao parsear DOM: %w", err)
			}

			// Extrair produtos da página atual
			doc.Find(".thumbnail, .product-wrapper").Each(func(i int, sel *goquery.Selection) {
				if strings.TrimSpace(sel.Text()) != "" {
					allProducts = append(allProducts, s.parseProductNode(sel, s.baseURL))
				}
			})

			// Logica de paginação
			nextURL := ""
			doc.Find("a.page-link[rel='next']").Each(func(i int, sl *goquery.Selection) {
				if href, ok := sl.Attr("href"); ok && href != "" {
					parsedBase, _ := url.Parse(urlStr)
					parsedNext, err := parsedBase.Parse(href)
					if err == nil {
						nextURL = parsedNext.String()
					}
				}
			})

			return nextURL, nil
		}(currentPageURL)

		if err != nil {
			return nil, err
		}
		currentPageURL = next
	}

	return allProducts, nil
}

func (s *TLSScraper) parseProductNode(sel *goquery.Selection, sourceURL string) domain.Product {
	// Nome
	name := strings.TrimSpace(sel.Find(".title").Text())
	if name == "" {
		name = strings.TrimSpace(sel.Find("a.title").Text())
	}

	// Preço
	rawPrice := strings.TrimSpace(sel.Find(".price").Text())
	priceVal, _ := strconv.ParseFloat(strings.ReplaceAll(strings.ReplaceAll(rawPrice, "$", ""), ",", ""), 64)

	// Descrição
	desc := strings.TrimSpace(sel.Find(".description").Text())

	// Rating (data-rating ou contando ícones de estrela)
	rating := 0
	if r, exists := sel.Find("p[data-rating]").Attr("data-rating"); exists {
		rating, _ = strconv.Atoi(r)
	} else {
		stars := sel.Find(".ratings span.ws-icon-star, .ratings span.glyphicon-star").Length()
		rating = stars
	}

	// Reviews
	rawReviews := strings.TrimSpace(sel.Find(".review-count").Text())
	re := regexp.MustCompile(`[0-9]+`)
	matches := re.FindString(rawReviews)
	reviews, _ := strconv.Atoi(matches)

	// Link
	link, _ := sel.Find("a.title").Attr("href")
	if link != "" {
		// Resolve links relativos
		if !strings.HasPrefix(link, "http") {
			parsedBase, _ := url.Parse(sourceURL)
			parsedLink, _ := parsedBase.Parse(link)
			link = parsedLink.String()
		}
	} else {
		link = sourceURL
	}

	return domain.Product{
		Name:        name,
		Price:       priceVal,
		Description: desc,
		Rating:      rating,
		Reviews:     reviews,
		URL:         link,
	}
}
