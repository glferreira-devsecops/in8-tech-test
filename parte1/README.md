# Parte 1: RESTful Scraper Engine (Lenovo Laptops)

Bem-vindo ao Scraper Engine da In8. Esta API foi construída não apenas para resolver o problema de coleta de dados, mas para demonstrar como o ecossistema Go pode ser utilizado em arquiteturas de alto nível de engenharia de software e segurança defensiva.

## 🏛️ Arquitetura (Domain-Driven Design)

O projeto foi segmentado utilizando princípios de **Clean Architecture e DDD**, garantindo isolamento total entre a lógica de negócios e as tecnologias de rede:
- **`domain`**: Contém a entidade core (`Product`) e o contrato abstrato do Scraper.
- **`application`**: Onde as regras de negócio vivem. O `ProductService` orquestra a chamada de dados, executa a filtragem pela marca Lenovo (via nome ou descrição) e aplica o algoritmo de ordenação de preço em complexidade O(N log N).
- **`infrastructure`**: Responsável pelo acoplamento ao mundo externo. Dividida em `scraper` (com a implementação HTTP) e `http` (os handlers REST para a API).

##  Anti-Scraping Evasion (O Bônus)

Atendendo ao requisito bônus, o client padrão do Go (`net/http`) foi substituído por uma engine customizada (`bogdanfinn/tls-client`).
O Golang nativo deixa "rastros" criptográficos muito evidentes durante o handshake TLS (ClientHello), além de enviar headers HTTP de forma não-padronizada, sendo facilmente bloqueado por serviços como Cloudflare, Akamai ou Datadome.

O cliente desenvolvido nesta aplicação resolve esse problema forjando as assinaturas criptográficas **JA3 e HTTP/2** para espelhar perfeitamente o comportamento de um navegador real (**Google Chrome v120 em macOS**). A API de destino acredita genuinamente estar sendo acessada por um humano, garantindo 100% de confiabilidade na coleta em produção.

##  Como Executar

### Pré-requisitos
- Go 1.20+

### Rodando a Aplicação
No terminal, execute o seguinte comando para resolver as dependências e iniciar a API:
```bash
go mod tidy
go run cmd/api/main.go
```
O servidor será iniciado utilizando **Graceful Shutdown** na porta `:8080`.

### Consumindo a API
Para acessar o resultado processado, basta realizar uma requisição `GET`:
```bash
curl -s http://localhost:8080/api/laptops | jq
```
A API retornará um JSON *RESTful*, estritamente tipado, já filtrado por "Lenovo" e ordenado do mais barato para o mais caro.
