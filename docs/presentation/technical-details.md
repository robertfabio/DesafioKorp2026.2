# Detalhamento técnico solicitado

Este documento responde, na mesma ordem, aos itens pedidos no enunciado do desafio.

## 1. Ciclos de vida do Angular

O projeto usa `OnInit` nas páginas que precisam buscar dados ao entrar na rota: Dashboard, Produtos, Detalhe do produto, Notas, Nova nota, Detalhe da nota, Impressão, Operações e Saúde do sistema.

Não há `OnDestroy` manual porque as requisições do `HttpClient` completam após uma resposta e a observação permanente da navegação usa `toSignal`, cujo ciclo de inscrição é administrado pelo contexto Angular. A detecção de mudanças usa `OnPush`, com Signals para dados, carregamento, erro e processamento.

## 2. Uso de RxJS

| Recurso | Finalidade no projeto |
| --- | --- |
| `Observable` e `HttpClient` | Fronteira assíncrona das APIs Billing e Inventory |
| `forkJoin` | Carregar em paralelo os indicadores do Dashboard e os dados necessários à edição da nota |
| `finalize` | Encerrar estados de carregamento mesmo quando a requisição falha |
| `catchError` e `of` | Converter falhas dos health checks em um estado visível e não interromper o painel |
| `filter` e `map` | Selecionar `NavigationEnd` e transformar a URL no contexto da página |
| `toSignal` | Integrar os eventos do Router ao estado reativo do shell |

Não existe retry automático cego no fechamento. O operador confirma a nova tentativa, e o backend reutiliza a chave determinística da nota.

## 3. Outras bibliotecas no frontend

| Biblioteca | Finalidade |
| --- | --- |
| Angular Forms | Reactive Forms e validação dos cadastros e itens |
| Angular Router | Rotas lazy-loaded, parâmetros de detalhe e retomada de rascunho |
| Angular Signals | Estado local previsível com `OnPush` |
| `@fontsource-variable/montserrat` | Fonte local, sem dependência de CDN em runtime |
| Vitest + jsdom | Testes unitários e de componentes |
| Playwright | Jornada crítica real no navegador |
| `@axe-core/playwright` | Verificação automatizada WCAG A/AA nas rotas e no documento impresso |

## 4. Componentes visuais

Não foi adotado Angular Material, Bootstrap ou outro kit de componentes. A interface usa HTML semântico e SCSS próprios conforme o [Design System Korp](../design-system/README.md), com tokens de cor, foco visível, estados que não dependem apenas de cor, responsividade e respeito a `prefers-reduced-motion`.

Essa escolha evita uma aparência genérica e mantém o bundle e a linguagem visual sob controle do produto.

A [suíte de acessibilidade](../../apps/web/e2e/accessibility.spec.ts) exercita oito rotas principais e os estados reais de detalhe do produto, nota fechada e impressão. A execução local de referência concluiu `9/9` testes Axe sem violações WCAG A/AA detectáveis. Essa automação complementa, mas não substitui, revisão por teclado e tecnologia assistiva.

## 5. Gerenciamento de dependências no Go

Cada microsserviço possui `go.mod` e `go.sum` próprios; o `go.work` da raiz organiza o desenvolvimento no monorepo sem misturar os módulos. A única dependência direta de runtime é `github.com/jackc/pgx/v5`, usada para pool, transações e acesso PostgreSQL.

As versões de Go, Node, PostgreSQL, Caddy e Goose são fixadas nas imagens Docker. Builds usam `npm ci` e Go Modules para serem reproduzíveis.

## 6. Frameworks no Go ou C#

A solução foi implementada em Go, não em C#. Os servidores usam `net/http` e o roteador da biblioteca padrão do Go; não há framework web nem ORM. Persistência usa SQL explícito com `pgx/v5`, e a composição das dependências acontece em `cmd/api/main.go` de cada serviço.

O domínio não importa HTTP, PostgreSQL, telemetria ou qualquer adapter.

## 7. Erros e exceções no backend

- erros esperados são sentinelas de domínio ou aplicação e são comparados com `errors.Is`;
- handlers convertem cada classe em status HTTP e corpo `application/problem+json` estáveis;
- `400`, `404`, `409`, `502` e `503` distinguem entrada inválida, ausência, conflito e indisponibilidade;
- falhas inesperadas retornam `500 INTERNAL_ERROR` sem stack trace ou detalhe interno;
- IDs de rota são validados como UUID antes de chegar ao banco;
- listagens de produtos, notas e movimentos usam `page` e `pageSize`, limite de `100` e proteção contra overflow do offset;
- handlers com corpo JSON possuem limite de 1 MiB e rejeitam campos desconhecidos, corpo vazio e documentos adicionais; o Inventory também exige `Content-Type: application/json`;
- clientes e servidores possuem timeout; os processos fazem graceful shutdown;
- o fechamento mantém a nota aberta em falha recuperável e nunca libera a impressão antes da confirmação do estoque.

Os tipos públicos estão versionados nos contratos [Billing](../../contracts/openapi/billing.yaml) e [Inventory](../../contracts/openapi/inventory.yaml).

## 8. LINQ

Não se aplica. O backend foi implementado em Go e não utiliza C# ou LINQ. Consultas e agregações necessárias são explícitas em SQL ou em código Go.

## Qualidade operacional e segurança

- **Correlação:** Billing e Inventory validam ou geram `X-Request-ID`; o Billing propaga o mesmo valor ao Inventory.
- **Telemetria:** logs JSON registram serviço, request ID, método, padrão estático da rota, status e duração. `GET /metrics` expõe contagem e soma de duração no formato Prometheus sem usar IDs como labels. Consulte a [arquitetura](../architecture/README.md#observabilidade-http).
- **Borda HTTP:** o Caddy aplica CSP, `nosniff`, proteção contra framing, políticas de referrer e permissões e remove `Server`. O [teste de headers](../../infra/caddy/security-headers.test.ps1) verifica uma resposta Angular e outra encaminhada ao Inventory; TLS e HSTS permanecem responsabilidade do ambiente publicado.
- **Dependências e análise estática:** [Dependabot](../../.github/dependabot.yml) está configurado para npm, Go Modules, Docker e GitHub Actions. O [workflow CodeQL](../../.github/workflows/codeql.yml) está configurado para Go e JavaScript/TypeScript. Isso descreve a configuração versionada, não uma execução remota verde.
- **Performance:** o build impõe budgets de `400 kB` para o bundle inicial e `10 kB` por estilo de componente. O [smoke e a baseline local](../quality/performance-budget.md) registram throughput e percentis apenas para comparações no mesmo ambiente, sem definir SLA.

## Evidências dos requisitos

| Requisito | Implementação | Evidência automatizada |
| --- | --- | --- |
| Produto persistido | Inventory + PostgreSQL + movimento inicial | testes de domínio, handler e integração |
| Nota sequencial e aberta | contador transacional no Billing | testes de domínio, aplicação e integração |
| Múltiplos itens | snapshots do catálogo armazenados no Billing | testes de aplicação e API |
| Indicador e fechamento | `PROCESSING`, `FAILED`, `COMPLETED` + feedback Angular | testes de componente e Playwright |
| Baixa de estoque | transação com update condicional e rollback total | integração PostgreSQL |
| Dois microsserviços | Billing e Inventory com bancos próprios | Compose e health checks |
| Falha e recuperação | erro controlado, nota aberta e retry idempotente | Playwright e roteiro de indisponibilidade |
| Concorrência opcional | duas requisições disputam saldo 1 | teste concorrente reproduzível |
| Idempotência opcional | chave + hash da requisição + replay | testes unitários e de integração |
| Acessibilidade | rotas principais, detalhes e documento | Axe + Playwright, `9/9` na execução local de referência |
| Borda HTTP | CSP e headers em respostas estáticas e proxied | script PowerShell determinístico |
| Entradas HTTP | UUID, paginação e JSON estritos | testes de handlers Billing e Inventory |
| Observabilidade | correlação, logs e métricas sem IDs em labels | testes dos middlewares de ambos os serviços |
| Performance | budgets de bundle e medição HTTP | build Angular + smoke informativo |

As decisões de arquitetura estão nos [ADRs](../adr/README.md), e a demonstração está organizada no [roteiro do vídeo](demo-script.md).
