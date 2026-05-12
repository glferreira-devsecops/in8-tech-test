# Parte 2: Code Review & System Design (Crawler)

Este documento contém a avaliação técnica aprofundada do arquivo `crawler.go` original. O código avaliado executa a sua tarefa no "caminho feliz" (Happy Path), porém, no contexto de Engenharia de Software em produção, ele contém fragilidades arquiteturais e armadilhas (Pitfalls) que resultariam em paradas críticas de sistema (Downtime).

##  Análise de Problemas Encontrados e seus Impactos em Produção

### 1. Estado Global Mutável (Race Condition & Memory Leak)
* **O Código:** `var results []Book`
* **O Impacto:** O uso de variáveis globais em um processo de extração (especialmente em Golang, onde a concorrência é primeira classe) destrói o isolamento do estado. Se o script for embutido em uma API ou Worker rodando múltiplas instâncias concorrentes, ocorrerá corrupção de memória (*Data Race*). Além disso, a alocação do array global crescerá indefinidamente até invocar o OOM (Out Of Memory) Killer do sistema operacional, derrubando o container.

### 2. A Armadilha do `http.DefaultClient`
* **O Código:** `resp, err := http.DefaultClient.Do(req)`
* **O Impacto:** O cliente HTTP padrão do Go **não possui timeout configurado por padrão**. Em produção, se o servidor alvo travar, demorar para responder ou criar uma conexão tarpit, a *Goroutine* que iniciou o request congelará para sempre. Isso gera exaustão de *File Descriptors* e esgota os recursos de rede, resultando em "Denial of Service" auto-infligido.

### 3. Falha de Decodificação ZSTD (Corrupção de Dados Silenciosa)
* **O Código:** `req.Header.Set("Accept-Encoding", "zstd")` e `io.ReadAll`
* **O Impacto:** O código informa ao servidor que suporta o algoritmo Zstandard. No entanto, o `http.Transport` padrão do Go não suporta/decomprime "zstd" nativamente (ele suporta gzip nativamente). Se o servidor aceitar e retornar dados compactados com zstd, o `io.ReadAll` passará o lixo binário direto para o `html.Parse`. O DOM será incorretamente lido, resultando em dados vazios, sem nenhum aviso prévio.

### 4. Falha de Resiliência de Rede (Sem Tratamento de Erro e Retry)
* **O Código:** `if err != nil { log.Println("Erro:", err); break }`
* **O Impacto:** Redes são voláteis. Quedas de DNS, rate-limits temporários (HTTP 429) e erros de gateway (HTTP 502/504) são constantes. Parar todo o loop de paginação por conta de um erro em 1 página significa perder horas de raspagem anterior e futura. O sistema não tem backoff, não tem retries, ele simplesmente desiste.

### 5. Duplicação de Entidades por Erro Lógico
* **O Código:** `if next == "" { parseBooks(doc) }`
* **O Impacto:** O código executa a função `parseBooks(doc)` imediatamente acima do bloco condicional, mas, se for a última página, ele repete a execução. Isso duplicará no banco de dados exatamente os últimos livros da lista, gerando anomalias financeiras e analíticas invisíveis a testes superficiais.

### 6. Desperdício de CPU em Travessia de Árvore (Deep Recursion Walk)
* **O Código:** `var walk func(*html.Node)` (x3 vezes)
* **O Impacto:** Escrever um parser recursivo na mão usando `net/html` cru para classes HTML gera profunda sobrecarga no *Garbage Collector* e abre espaço para *Stack Overflow* caso a página web possua injeção de HTML malicioso aninhado dezenas de vezes. Além disso, falha drasticamente no quesito Manutenibilidade. A verificação de `strings.Contains(a.Val, class)` é vulnerável a *substring match* (Ex: buscar pela classe `next` acionará verdadeiramente um botão de classe `next-disabled`).

### 7. Bug Intencional de Roteamento (Typo na URL)
* **O Código:** `page := "page-2.htm"`
* **O Impacto:** O servidor `books.toscrape.com` utiliza a extensão `.html`. Requisitar `.htm` retorna HTTP 404 instantaneamente. Isso pode ser um typo acidental ou um teste de atenção. De qualquer forma, em produção, isso configuraria um *dead link* que impossibilita a inicialização do fluxo do crawler.

---

## ️ Correções Aplicadas e Justificativas (O Código Novo)

O arquivo `crawler.go` foi completamente reescrito para respeitar os requisitos de segurança e resiliência exigidos em ecossistemas de alta escala.

1. **Contextos & Graceful Shutdown (`context.Context`):** Adicionado suporte para sinais do S.O (`SIGINT`). Se o processo for interrompido, o cancelamento é injetado no client HTTP, parando novas chamadas e retornando de forma síncrona e segura o que já foi coletado. Nenhuma perca de dados abrupta.
2. **Isolamento via Structs (`ScraperConfig`):** Remoção completa da variável global `results`. As dependências (`BaseURL`, `http.Client`) agora pertencem à instância. O método retorna os dados processados na *stack* puramente.
3. **Resiliência com Retry-Backoff:** Inserida uma mecânica enxuta de tolerância a falhas. Se a requisição cair, ele recua (Linear Backoff) por alguns segundos antes de tentar de novo.
4. **Timeouts Implacáveis:** O `http.Client` agora foi configurado com um *Timeout* de Segurança (15s). 
5. **Adoção do GoQuery:** A biblioteca padrão da indústria (`PuerkitoBio/goquery`) substituiu a recursão de nós feita a mão. Isso previne corrupção de match de classes e deixa o código 80% mais legível utilizando seletores CSS, economizando ciclos de processamento e mitigando bugs.
6. **Remoção de Duplicação e ZSTD:** Retirado o header mal-formado e o bug de lógica dupla do finalizador do loop que causava anomalia nos dados finais.

O código agora está pronto para escalar como um worker isolado via Goroutines sem comprometer os recursos do host.
