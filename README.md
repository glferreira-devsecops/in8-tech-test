# In8 Tech Test: Golang Scraper & Code Review

Bem-vindo ao repositório do teste técnico para Engenharia de Software da In8. 

Embora o desafio tenha sido direcionado ao nível Júnior, as entregas contidas neste repositório foram desenhadas seguindo estritamente os **padrões da indústria para níveis Pleno/Sênior**. O objetivo é demonstrar não apenas conhecimento da linguagem, mas o domínio de **Clean Architecture, segurança ofensiva/defensiva em redes e resiliência de sistemas**.

Todo o código foi escrito seguindo o que há de mais moderno na linguagem, incluindo o roteamento nativo aprimorado da versão **Go 1.22+**.

---

## Estrutura do Repositório

O repositório é dividido nas duas etapas solicitadas no briefing:

### [Parte 1: O Desafio Prático (Scraper API)](./parte1)
Um microsserviço completo em Golang, projetado para extrair informações do site da *WebScraper.io*.
*   **Domain-Driven Design (DDD):** Isolamento total entre a lógica de negócios (filtro/ordenação) e as abstrações de rede e entrega (HTTP/Scraping).
*   **Bônus Concluído (Evasion Techniques):** Para suprir o requisito bônus, em vez de utilizar o client genérico `net/http` nativo do Go (que sofre bloqueio imediato de WAFs como Cloudflare devido à sua assinatura criptográfica), o código utiliza **JA3 / TLS Fingerprint Spoofing**. A API acessa o site-alvo espelhando exatamente os pacotes TCP de um navegador *Google Chrome v120 rodando em macOS*, tornando o scraper "invisível" aos sistemas anti-bot modernos.
*   **Graceful Shutdown:** O servidor está preparado para interceptar sinais do sistema (SIGINT/SIGTERM) e drenar conexões ativas antes de morrer.

**[Leia a Documentação Técnica da Parte 1](./parte1/README.md)**

---

### [Parte 2: Revisão de Código (Crawler Refatorado)](./parte2)
A avaliação e reconstrução de um código-legado instável e propenso a paradas em produção.
*   **Code Review Profundo:** Analisei o arquivo apontando as vulnerabilidades de arquitetura, desde o uso de variáveis globais que causariam *Race Conditions* e estourariam a memória RAM (OOM Killer), até o erro catastrófico do uso da biblioteca HTTP nativa sem *Timeouts*.
*   **Refatoração Sênior:** O código novo (`crawler.go`) usa *Contextos* para gerenciar a concorrência, implementa **Retry Lineares com Backoff** para lidar com HTTP 429 / 502, e substitui as recursões nativas ineficientes por varreduras de DOM robustas com o `goquery`.
*   **O Bug Oculto:** Documentei até mesmo uma possível falha "plantada" no script original (uma requisição para `page-2.htm` no lugar de `.html`, que quebrava o script com um Error 404).

**[Leia o Dossiê de Code Review da Parte 2](./parte2/README.md)**

---

## Como Rodar

Ambas as pastas são módulos Go isolados e não possuem conflito de dependências. Acesse o subdiretório de interesse e execute:

```bash
cd parte1
go mod tidy
go run cmd/api/main.go
# Em outro terminal: curl -s http://localhost:8080/api/laptops
```

```bash
cd parte2
go mod tidy
go run crawler.go
```

---

> *Desenhado e arquitetado por Gabriel Ferreira. Focado em escalabilidade, manutenibilidade e segurança de borda.*
