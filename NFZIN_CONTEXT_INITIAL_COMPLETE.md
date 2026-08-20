# NFZIN — Contexto Inicial, Blueprint de Produto, Design System e Arquitetura Corporativa

> **Status:** blueprint histórico e backlog de evolução. Para o estado executável do MVP, consulte `README.md`, `docs/architecture/README.md`, as specs aprovadas e os ADRs aceitos. Itens como RabbitMQ, observabilidade completa, IA e MCP não são apresentados como implementados.

> **Objetivo:** este arquivo é a **fonte de contexto inicial e de decisões do projeto**. Ele deve orientar pessoas, IA coding agents, PRs, specs, testes e decisões arquiteturais durante toda a implementação. O objetivo é transformar o desafio de emissão de notas fiscais em um projeto com qualidade de software corporativo: UI Korp-native, responsiva e animada; Angular moderno; microsserviços em Go com Clean Architecture; PostgreSQL; RabbitMQ; SDD (Spec-Driven Development); GitFlow; contratos OpenAPI/AsyncAPI; idempotência; concorrência; observabilidade; testes; resiliência; performance e pipeline de entrega.
>
> **Regra de ouro:** não adicionar tecnologia por aparência. Cada tecnologia deve existir para proteger uma propriedade concreta do sistema: consistência, resiliência, rastreabilidade, UX, segurança ou performance mensurável.
>
> **Importante:** o desafio técnico fornecido pede um sistema simplificado de notas fiscais. A arquitetura abaixo deixa o domínio preparado para uma integração fiscal real, mas uma integração jurídica/fiscal de produção com NF-e/NFS-e deve ficar atrás de um `FiscalGateway` e ser validada contra a documentação oficial vigente.

---

## 0. Sumário

1. Visão do produto
2. Escopo obrigatório do desafio
3. Escopo ampliado
4. Princípios arquiteturais
5. Stack
6. SDD — Spec-Driven Development
7. Monorepo
8. Arquitetura geral
9. Bounded contexts
10. Clean Architecture em Go
11. Modelo de domínio
12. PostgreSQL
13. API HTTP
14. RabbitMQ e arquitetura orientada a eventos
15. Saga de fechamento/impressão
16. Transactional Outbox e Inbox
17. Idempotência
18. Concorrência de estoque
19. Tratamento de falhas
20. Integração fiscal real
21. Angular
22. Design System Korp
23. Responsividade
24. Motion e linguagem visual Korp
25. Estado, RxJS e Signals
26. Fluxos da UI
27. Acessibilidade
28. Performance frontend
29. Performance backend
30. Compressão e edge
31. Segurança
32. Observabilidade
33. Testes
34. Chaos/failure testing
35. Load testing
36. CI/CD
37. Docker Compose
38. Configuração
39. Convenções
40. ADRs
41. Roadmap de implementação
42. Definition of Done
43. Roteiro da apresentação
44. Anti-patterns
45. Referências técnicas
46. Referência visual / arquitetura final
47. Referências oficiais
48. Próximos artefatos
49. Operating Model do projeto
50. Domínio SDD — Spec-Driven Development
51. Domínio GitFlow
52. Política RabbitMQ e mensageria
53. Pacote máximo de diferenciais do desafio
54. Matriz de rastreabilidade e demonstração
55. Regras para IA / coding agents
56. Checklist de início da implementação

---

# 1. Visão do produto

Nome de trabalho:

```text
NFZIN
```

Proposta:

```text
ERP fiscal corporativo
        +
identidade visual Korp
        +
azul petróleo + magenta
        +
geometria industrial
        +
microinterações técnicas
        =
produto fiscal memorável sem parecer dashboard genérico
```

A aplicação deve transmitir:

- rapidez;
- clareza;
- confiabilidade;
- personalidade;
- resposta visual imediata;
- estados de carregamento bem trabalhados;
- erros compreensíveis;
- sensação de ferramenta corporativa madura.

Não queremos apenas:

```text
Angular -> REST -> banco
```

Queremos:

```text
Angular SPA
    |
    | HTTP + SSE
    v
Edge / Reverse Proxy
    |
    +----------------------+
    |                      |
    v                      v
Billing Service       Inventory Service
    |                      |
PostgreSQL             PostgreSQL
    |                      |
    +-------- RabbitMQ ----+
             |
      eventos assíncronos
```

---

# 2. Escopo obrigatório do desafio

O documento do desafio exige:

## 2.1 Cadastro de produtos

Campos:

- código;
- descrição;
- saldo disponível em estoque.

## 2.2 Cadastro de notas

- numeração sequencial;
- status inicial `Aberta`;
- inclusão de múltiplos produtos;
- quantidade por produto.

## 2.3 Impressão

Ao solicitar impressão:

1. mostrar processamento;
2. aceitar somente nota `Aberta`;
3. atualizar estoque;
4. finalizar nota como `Fechada`;
5. impedir nova impressão da mesma nota.

## 2.4 Microsserviços

No mínimo:

```text
Inventory Service
Billing Service
```

## 2.5 Banco real

Escolha:

```text
PostgreSQL
```

## 2.6 Tratamento de falha

Demonstrar falha de um microsserviço e recuperação apropriada.

## 2.7 Opcionais que serão tratados como obrigatórios neste projeto

- concorrência;
- idempotência.

IA pode existir, mas não deve desviar o foco do sistema fiscal.

---

# 3. Escopo ampliado

## Produto

- dashboard;
- gestão de produtos;
- gestão de notas;
- visualização detalhada;
- histórico de eventos;
- pré-visualização;
- documento imprimível;
- busca;
- filtros;
- paginação;
- auditoria;
- status de processamento;
- retry seguro;
- página de saúde do sistema.

## Backend

- Clean Architecture;
- DDD tático leve;
- CQRS leve;
- Saga;
- Transactional Outbox;
- Transactional Inbox;
- RabbitMQ;
- quorum queues;
- publisher confirms;
- manual acknowledgements;
- DLQ;
- retry;
- idempotency keys;
- concorrência segura;
- atomic stock updates;
- observabilidade distribuída;
- graceful shutdown;
- health/readiness endpoints;
- rate limiting;
- correlation IDs;
- structured logging;
- OpenAPI;
- AsyncAPI.

## Frontend

- Angular moderno;
- standalone;
- zoneless;
- Signals;
- RxJS;
- Angular Aria;
- design system próprio;
- SVG assets;
- Rive opcional para ilustrações técnicas interativas;
- animações CSS nativas;
- responsive layout;
- loading skeletons;
- toasts;
- dialogs;
- accessibility;
- print styles;
- SSE para progresso.

---

# 4. Princípios arquiteturais

## 4.1 Regra de dependência

```text
Domain
  ^
  |
Application
  ^
  |
Ports
  ^
  |
Adapters
```

O domínio não conhece:

- HTTP;
- PostgreSQL;
- RabbitMQ;
- JSON;
- framework;
- logs;
- Docker.

## 4.2 Cada serviço é dono dos próprios dados

```text
Billing DB != Inventory DB
```

Mesmo que os dois bancos rodem no mesmo cluster PostgreSQL localmente.

Nunca:

```text
Billing -> SELECT inventory.products
```

Comunicação ocorre por contrato.

## 4.3 REST para intenção imediata

Exemplos:

```text
criar nota
buscar nota
listar produtos
solicitar fechamento
```

## 4.4 Eventos para coordenação assíncrona

```text
invoice.close.requested
stock.consumed
stock.rejected
invoice.closed
```

## 4.5 Exactly-once não será assumido

Modelo real:

```text
at-least-once delivery
        +
idempotent consumers
        +
outbox/inbox
        =
efeito de negócio efetivamente único
```

## 4.6 Tudo crítico deve ser observável

O sistema precisa responder:

```text
qual request iniciou isso?
qual evento foi enviado?
qual consumidor processou?
quanto demorou?
qual query demorou?
por que a nota falhou?
```

---

# 5. Stack

## 5.1 Frontend

```text
Angular 22
TypeScript
Angular Signals
RxJS
HttpClient
Angular Aria
Angular CDK
Signal Forms ou Reactive Forms
Tailwind CSS
CSS Variables
SVG
Rive
Vitest
Playwright
```

### Animações

```text
CSS transitions
CSS keyframes
animate.enter
animate.leave
Rive opcional para ilustrações técnicas
```

Evitar `@angular/animations` em novo código.

## 5.2 Backend

```text
Go 1.26.x
net/http
chi
pgx/v5
sqlc
goose
rabbitmq/amqp091-go
slog
OpenTelemetry
```

## 5.3 Infra local

```text
Docker Compose
PostgreSQL
RabbitMQ
Caddy
OpenTelemetry Collector
Prometheus
Grafana
Tempo
```

Loki pode ser adicionado para centralizar logs.

## 5.4 Contratos

```text
OpenAPI 3.2
AsyncAPI 3.1
JSON Schema
```

---

# 6. SDD — Spec-Driven Development

Neste projeto, **SDD = Spec-Driven Development**.

Fluxo:

```text
spec
 -> acceptance criteria
 -> contract
 -> domain
 -> tests
 -> implementation
 -> observability
 -> documentation
```

Não:

```text
codar
 -> descobrir arquitetura no meio
 -> documentar depois
```

## 6.1 Estrutura

```text
/specs
├── product/
│   ├── vision.md
│   └── glossary.md
├── features/
│   ├── create-product.md
│   ├── create-invoice.md
│   ├── add-invoice-item.md
│   ├── close-invoice.md
│   └── retry-failed-invoice.md
├── contracts/
│   ├── openapi.yaml
│   └── asyncapi.yaml
├── architecture/
│   ├── system-context.md
│   ├── containers.md
│   ├── sequences.md
│   └── failure-modes.md
└── adr/
    ├── ADR-001-microservices.md
    ├── ADR-002-rabbitmq.md
    ├── ADR-003-transactional-outbox.md
    ├── ADR-004-database-per-service.md
    └── ADR-005-ui-headless.md
```

## 6.2 Template de feature spec

```md
# Feature: Close Invoice

## Goal
Fechar uma nota aberta após consumir estoque de todos os itens.

## Preconditions
- invoice existe
- invoice.status == OPEN
- possui pelo menos um item

## Invariants
- uma nota fechada nunca volta para aberta
- estoque nunca fica negativo
- repetir a operação não consome estoque novamente

## Command
POST /v1/invoices/{id}/close

## Success
202 Accepted

## Events
invoice.close.requested.v1
stock.consumed.v1
invoice.closed.v1

## Failures
OUT_OF_STOCK
INVOICE_ALREADY_CLOSED
INVENTORY_UNAVAILABLE
PROCESSING_TIMEOUT

## Observability
trace
metrics
audit event
```

## 6.3 Definition of Ready

Nenhuma feature entra em implementação sem:

- regra descrita;
- inputs;
- outputs;
- estados;
- falhas;
- contrato;
- critério de aceite;
- impacto no domínio;
- impacto observacional.

---

# 7. Monorepo

```text
Korp_Teste_FabioRoberto/
│
├── apps/
│   └── web/
│       ├── src/
│       ├── public/
│       ├── package.json
│       └── angular.json
│
├── services/
│   ├── billing/
│   │   ├── cmd/
│   │   ├── internal/
│   │   ├── migrations/
│   │   ├── db/
│   │   ├── go.mod
│   │   └── Dockerfile
│   └── inventory/
│       ├── cmd/
│       ├── internal/
│       ├── migrations/
│       ├── db/
│       ├── go.mod
│       └── Dockerfile
│
├── contracts/
│   ├── openapi/
│   └── asyncapi/
├── specs/
├── infra/
│   ├── caddy/
│   ├── rabbitmq/
│   ├── postgres/
│   ├── otel/
│   ├── prometheus/
│   └── grafana/
├── scripts/
├── tests/
│   ├── e2e/
│   ├── load/
│   └── chaos/
├── .github/workflows/
├── docker-compose.yml
├── Makefile
├── go.work
├── README.md
└── ARCHITECTURE.md
```

---

# 8. Arquitetura geral

```mermaid
flowchart LR
    U[Browser] --> C[Caddy]
    C --> A[Angular SPA]
    C --> B[Billing API]
    C --> I[Inventory API]
    B --> BDB[(Billing PostgreSQL)]
    I --> IDB[(Inventory PostgreSQL)]
    B --> R[(RabbitMQ)]
    I --> R
    R --> B
    R --> I
    B --> SSE[SSE Progress]
    SSE --> U
    B --> O[OpenTelemetry Collector]
    I --> O
```

## 8.1 CRUD comum

```text
Angular
 -> HTTP
 -> API
 -> use case
 -> repository
 -> PostgreSQL
 -> response
```

## 8.2 Fechamento da nota

```text
Angular
 -> Billing
 -> Billing DB + Outbox
 -> RabbitMQ
 -> Inventory
 -> Inventory DB + Outbox
 -> RabbitMQ
 -> Billing
 -> Billing DB
 -> SSE
 -> Angular
```

---

# 9. Bounded contexts

## Billing

Responsável por:

- nota;
- número;
- itens;
- status;
- processo de fechamento;
- documento;
- auditoria da nota;
- integração fiscal futura.

Não sabe como estoque é armazenado.

## Inventory

Responsável por:

- produto;
- código;
- descrição;
- saldo;
- movimentação de estoque;
- concorrência;
- rejeição por falta de saldo.

Não sabe como nota é persistida.

---

# 10. Clean Architecture em Go

Exemplo Billing:

```text
services/billing/
├── cmd/
│   ├── api/main.go
│   └── worker/main.go
├── internal/
│   ├── domain/
│   │   ├── invoice.go
│   │   ├── invoice_item.go
│   │   ├── errors.go
│   │   └── events.go
│   ├── application/
│   │   ├── commands/
│   │   │   ├── create_invoice.go
│   │   │   └── close_invoice.go
│   │   ├── queries/
│   │   │   ├── get_invoice.go
│   │   │   └── list_invoices.go
│   │   └── services/
│   ├── ports/
│   │   ├── repositories/
│   │   │   ├── invoice_repository.go
│   │   │   ├── outbox_repository.go
│   │   │   └── inbox_repository.go
│   │   ├── messaging/event_publisher.go
│   │   ├── clock.go
│   │   └── id_generator.go
│   └── adapters/
│       ├── http/
│       ├── postgres/
│       ├── rabbitmq/
│       ├── telemetry/
│       └── fiscal/
├── migrations/
└── db/
    ├── queries/
    └── sqlc.yaml
```

## 10.1 Regra

`domain/` importa apenas stdlib.

Application depende de interfaces/ports.

Adapters implementam ports.

## 10.2 Exemplo

```go
type InvoiceRepository interface {
    Save(ctx context.Context, invoice *domain.Invoice) error
    ByID(ctx context.Context, id domain.InvoiceID) (*domain.Invoice, error)
}
```

O use case conhece `InvoiceRepository`, não `PostgresInvoiceRepository`.

---

# 11. Modelo de domínio

## Product

```text
Product
├── ID
├── Code
├── Description
├── Balance
├── Version
├── CreatedAt
└── UpdatedAt
```

Invariantes:

```text
Code != empty
Description != empty
Balance >= 0
```

## Invoice

```text
Invoice
├── ID
├── SequentialNumber
├── Series
├── BusinessStatus
├── ProcessingStatus
├── Items[]
├── CreatedAt
├── UpdatedAt
└── ClosedAt
```

Status de negócio:

```text
OPEN
CLOSED
```

Status operacional separado:

```text
IDLE
PROCESSING
FAILED
```

Isso preserva o requisito do desafio e evita misturar estado técnico com estado de negócio.

## InvoiceItem

Guardar snapshot:

```text
ProductID
ProductCode
ProductDescription
Quantity
UnitValue
```

## StockMovement

```text
stock_movements
├── id
├── product_id
├── type
├── quantity
├── balance_before
├── balance_after
├── reference_type
├── reference_id
├── idempotency_key
└── created_at
```

Tipos:

```text
INITIAL
IN
OUT_INVOICE
ADJUSTMENT
```

---

# 12. PostgreSQL

## Billing

```text
invoices
invoice_items
invoice_counters
operations
idempotency_keys
outbox_events
inbox_events
audit_events
```

## Inventory

```text
products
stock_movements
outbox_events
inbox_events
audit_events
```

## Numeração sequencial

Opção simples:

```sql
CREATE SEQUENCE invoice_number_seq;
```

Se quiser contador estritamente transacional:

```sql
CREATE TABLE invoice_counters (
    series TEXT PRIMARY KEY,
    next_number BIGINT NOT NULL
);
```

Na mesma transação:

```sql
SELECT next_number
FROM invoice_counters
WHERE series = $1
FOR UPDATE;

UPDATE invoice_counters
SET next_number = next_number + 1
WHERE series = $1;
```

## Índices

```sql
CREATE INDEX idx_invoices_created_at
ON invoices (created_at DESC);

CREATE INDEX idx_invoices_status_created
ON invoices (business_status, created_at DESC);

CREATE UNIQUE INDEX idx_invoices_series_number
ON invoices (series, sequential_number);

CREATE UNIQUE INDEX idx_products_code
ON products (code);
```

Outbox:

```sql
CREATE INDEX idx_outbox_unpublished
ON outbox_events (created_at)
WHERE published_at IS NULL;
```

## SQL

Usar `sqlc` para manter SQL explícito e tipos Go gerados.

## Migrations

Usar `goose`.

---

# 13. API HTTP

Base:

```text
/api/v1
```

## Products

```http
POST /api/v1/products
GET  /api/v1/products
GET  /api/v1/products/{id}
PATCH /api/v1/products/{id}
GET  /api/v1/products/{id}/movements
```

## Invoices

```http
POST   /api/v1/invoices
GET    /api/v1/invoices
GET    /api/v1/invoices/{id}
POST   /api/v1/invoices/{id}/items
DELETE /api/v1/invoices/{id}/items/{itemId}
POST   /api/v1/invoices/{id}/close
GET    /api/v1/invoices/{id}/document
```

## Fechamento

```http
POST /api/v1/invoices/{id}/close
Idempotency-Key: 019...
```

Resposta:

```http
202 Accepted
```

```json
{
  "operationId": "019...",
  "invoiceId": "019...",
  "status": "PROCESSING"
}
```

## Operation

```http
GET /api/v1/operations/{operationId}
```

```json
{
  "id": "019...",
  "state": "PROCESSING",
  "step": "WAITING_STOCK"
}
```

## SSE

```http
GET /api/v1/operations/{operationId}/events
Accept: text/event-stream
```

Eventos:

```text
processing.started
inventory.waiting
stock.consumed
invoice.closed
document.ready
```

## Erros

```json
{
  "type": "OUT_OF_STOCK",
  "title": "Estoque insuficiente",
  "status": 409,
  "detail": "O produto PROD-001 possui saldo 1 e a nota solicita 2.",
  "traceId": "..."
}
```

Nunca retornar stack trace ao cliente.

---

# 14. RabbitMQ e eventos

## Exchange

```text
nfzin.events
exchange type = topic
durable = true
```

## Eventos

```text
billing.invoice.close.requested.v1
inventory.stock.consumed.v1
inventory.stock.rejected.v1
billing.invoice.closed.v1
billing.invoice.close.failed.v1
```

## Filas

```text
inventory.stock.consume.q
billing.stock.result.q
billing.audit.q
```

DLQ:

```text
inventory.stock.consume.dlq
billing.stock.result.dlq
```

## Quorum queues

Para mensagens críticas:

```text
x-queue-type = quorum
```

## Publisher confirms

```text
publisher
   |
   | publish
   v
RabbitMQ
   |
   | confirm
   v
publisher marca outbox como publicada
```

## Ack manual

```text
receive
 -> begin DB transaction
 -> inbox dedupe
 -> execute operation
 -> write outbox
 -> commit
 -> ACK
```

## Prefetch

Começar conservador:

```text
prefetch = 20
```

Ajustar por benchmark.

## Envelope

```json
{
  "eventId": "019...",
  "eventType": "billing.invoice.close.requested",
  "eventVersion": 1,
  "occurredAt": "2026-08-15T18:00:00Z",
  "aggregateId": "019...",
  "correlationId": "019...",
  "causationId": "019...",
  "traceparent": "...",
  "data": {}
}
```

---

# 15. Saga de fechamento/impressão

Fechamento é transação distribuída.

Não criar transação SQL atravessando dois bancos.

Use Saga.

## State machine

```text
OPEN
 |
 | close
 v
PROCESSING_STOCK
 |
 +-------------------------+
 |                         |
 | stock.consumed          | stock.rejected
 v                         v
CLOSED                    OPEN
                          +
                         FAILED processing state
```

## Fluxo

```mermaid
sequenceDiagram
    participant U as Angular
    participant B as Billing
    participant BDB as Billing DB
    participant R as RabbitMQ
    participant I as Inventory
    participant IDB as Inventory DB

    U->>B: POST /invoices/:id/close + Idempotency-Key
    B->>BDB: TX: mark processing + outbox event
    B-->>U: 202 operationId

    B->>R: publish invoice.close.requested
    R->>I: consume

    I->>IDB: atomic stock update
    I->>IDB: stock movement + outbox
    I-->>R: ACK

    I->>R: publish stock.consumed
    R->>B: consume

    B->>BDB: close invoice
    B->>BDB: outbox invoice.closed
    B-->>R: ACK

    B-->>U: SSE invoice.closed
```

---

# 16. Transactional Outbox e Inbox

## Problema

Errado:

```go
db.Commit()
rabbit.Publish()
```

Se cair no meio, DB muda e evento some.

## Outbox

Mesma transação:

```text
UPDATE aggregate
INSERT outbox_event
COMMIT
```

Schema:

```sql
CREATE TABLE outbox_events (
    id UUID PRIMARY KEY,
    aggregate_id UUID NOT NULL,
    event_type TEXT NOT NULL,
    routing_key TEXT NOT NULL,
    payload JSONB NOT NULL,
    headers JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ
);
```

Worker:

```sql
SELECT *
FROM outbox_events
WHERE published_at IS NULL
ORDER BY created_at
LIMIT 100
FOR UPDATE SKIP LOCKED;
```

Após publisher confirm:

```sql
UPDATE outbox_events
SET published_at = now()
WHERE id = $1;
```

## Inbox

```sql
CREATE TABLE inbox_events (
    event_id UUID PRIMARY KEY,
    event_type TEXT NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

Se já existe:

```text
ACK
sem efeito adicional
```

---

# 17. Idempotência

## API

Cliente gera chave única e envia:

```http
Idempotency-Key
```

Tabela:

```sql
CREATE TABLE idempotency_keys (
    key TEXT PRIMARY KEY,
    operation TEXT NOT NULL,
    request_hash TEXT NOT NULL,
    status_code INT,
    response JSONB,
    created_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ
);
```

Regras:

```text
mesma key + mesmo payload -> resposta lógica anterior
mesma key + payload diferente -> 409 IDEMPOTENCY_KEY_REUSED
```

Usar em:

```text
close invoice
stock consumption
external fiscal authorization
cancel
retry
```

---

# 18. Concorrência de estoque

Cenário:

```text
saldo = 1
nota A -> 1
nota B -> 1
```

Nunca:

```text
SELECT balance
if balance >= qty
UPDATE
```

## Atomic update

```sql
UPDATE products
SET
    balance = balance - $1,
    version = version + 1,
    updated_at = now()
WHERE id = $2
  AND balance >= $1
RETURNING balance;
```

Se `0 rows`:

```text
OUT_OF_STOCK
```

## Mesma transação

```text
UPDATE balance
INSERT stock_movement
INSERT inbox_event
INSERT outbox_event
COMMIT
```

## Lock explícito

Quando a regra precisar de leitura + decisão complexa:

```sql
SELECT ... FOR UPDATE
```

Transações curtas.

---

# 19. Tratamento de falhas

## Inventory offline

```text
Billing aceita comando
evento fica durável na fila
Inventory cai
UI mostra PROCESSING
Inventory volta
evento é processado
nota finaliza
```

Isso demonstra recuperação real.

## Timeout de UX

A UI não deve ficar presa:

```text
"A operação continua sendo processada.
Você pode sair desta tela e acompanhar depois."
```

## Retry

Somente para falha transitória.

Não retry para:

```text
OUT_OF_STOCK
VALIDATION_ERROR
INVOICE_ALREADY_CLOSED
```

## Backoff

Exemplo:

```text
1s
5s
30s
2m
```

Depois DLQ.

## DLQ

Cada DLQ precisa de:

- métrica;
- dashboard;
- replay controlado;
- documentação.

## Graceful shutdown

1. readiness false;
2. parar de aceitar novas requests;
3. terminar requests ativas;
4. parar consumers;
5. fechar RabbitMQ;
6. fechar Postgres;
7. flush telemetry.

---

# 20. Integração fiscal real

O teste não exige autorização real em SEFAZ.

Não acoplar o domínio.

```go
type FiscalGateway interface {
    Authorize(ctx context.Context, doc FiscalDocument) (Authorization, error)
    Cancel(ctx context.Context, request CancelRequest) error
}
```

Adapters:

```text
LocalFiscalGateway
NFeSefazGateway
NFSeNationalGateway
ThirdPartyFiscalGateway
```

Para o desafio:

```text
LocalFiscalGateway
```

Para produção real, validar documentação oficial de:

- schemas;
- assinatura digital;
- certificado;
- regras tributárias;
- homologação;
- autorização;
- rejeições;
- eventos;
- cancelamentos;
- DANFE/DANFSe;
- contingência;
- notas técnicas vigentes.

---

# 21. Angular

## Estrutura

```text
apps/web/src/app/
├── core/
│   ├── api/
│   ├── config/
│   ├── http/
│   ├── interceptors/
│   └── observability/
├── shared/
│   ├── ui/
│   ├── icons/
│   ├── directives/
│   ├── pipes/
│   └── utils/
├── features/
│   ├── dashboard/
│   ├── products/
│   ├── invoices/
│   ├── operations/
│   └── system-health/
├── layout/
│   ├── shell/
│   ├── sidebar/
│   ├── topbar/
│   └── mobile-nav/
└── app.routes.ts
```

Feature invoices:

```text
features/invoices/
├── domain/
├── data-access/
├── pages/
└── components/
```

---

# 21.1 Referência visual da Korp

A direção visual foi revisada a partir do site público atual da Korp e dos materiais visuais do desafio.

Elementos preservados:

```text
azul petróleo corporativo
magenta Viasoft
azul claro secundário
tipografia geométrica sans
uso forte de uppercase em chamadas
composição limpa
linguagem industrial e orientada a dados
```

Paleta de referência utilizada no projeto:

```text
Korp Navy   #2B4859
Korp Pink   #FC064B
Korp Blue   #8CB2CA
White       #FFFFFF
```

A interface do desafio não será uma cópia do site institucional: ela traduz essa identidade para um **produto operacional denso**, apropriado para emissão fiscal, estoque, mensageria e observabilidade.

---

# 22. Design System Korp

A direção visual deixa de ser o cartoon preto e branco e passa a ser **Korp-native**: corporativa, industrial, técnica, moderna e alinhada à identidade visual pública da empresa, sem simplesmente copiar o site institucional.

O objetivo é criar uma interface que pareça uma evolução natural da marca para um produto web de operação fiscal.

## 22.1 Princípio criativo

```text
Korp institucional
        +
produto SaaS corporativo moderno
        +
linguagem industrial
        +
dados densos e legíveis
        +
motion funcional
        =
Korp Fiscal Challenge UI
```

A interface deve transmitir:

- robustez;
- controle;
- rastreabilidade;
- precisão;
- velocidade;
- confiança operacional.

Esses conceitos são coerentes com a comunicação institucional da Korp, que enfatiza controle, rastreabilidade, custos, indústria, logística e gestão orientada a dados.

---

## 22.2 Paleta de marca

Paleta principal extraída/reconstruída a partir do logotipo e dos assets públicos da Korp:

```css
:root {
  /* Brand */
  --korp-navy-950: #172D38;
  --korp-navy-900: #203B49;
  --korp-navy-800: #2B4859; /* cor principal do logotipo */
  --korp-navy-700: #365B70;
  --korp-navy-600: #48738A;

  --korp-pink-600: #D90445;
  --korp-pink-500: #FC064B; /* acento principal do logotipo */
  --korp-pink-400: #FF376E;
  --korp-pink-100: #FFE6EE;

  --korp-blue-400: #8CB2CA; /* presente em ilustrações públicas do site */
  --korp-blue-200: #C9DCE8;
  --korp-blue-100: #E8F1F6;

  /* Neutral */
  --surface-0: #FFFFFF;
  --surface-50: #F8FAFB;
  --surface-100: #F1F5F7;
  --surface-200: #E4EBEF;

  --text-950: #13242D;
  --text-700: #40545F;
  --text-500: #71838C;
  --border: #D8E2E7;

  /* Semantic */
  --success-600: #197A5B;
  --success-100: #E6F5EF;

  --warning-600: #A56800;
  --warning-100: #FFF3D6;

  --danger-600: #C92A45;
  --danger-100: #FDE9ED;

  --info-600: #336D8B;
  --info-100: #E7F2F8;
}
```

### Regra de uso

```text
70% neutros / branco
20% Korp Navy
 8% Korp Blue
 2% Korp Pink
```

O magenta deve ser um **acento forte**, não a cor de fundo de toda a interface.

Usar principalmente em:

- CTA primário;
- estado ativo;
- progress indicator;
- detalhe de gráfico;
- foco;
- pequenas superfícies de destaque.

O azul petróleo assume a maior parte da identidade estrutural:

- sidebar;
- headings;
- ícones principais;
- bordas fortes;
- topbar;
- textos de destaque.

---

## 22.3 Gradient de marca

O material visual da Korp combina azul escuro com a faixa magenta da Viasoft.

Criar um gradient de produto controlado:

```css
--gradient-korp:
  linear-gradient(
    105deg,
    #2B4859 0%,
    #2B4859 42%,
    #73405C 72%,
    #FC064B 100%
  );
```

Usar apenas em superfícies especiais:

```text
hero
top accent
progress bar
selected command palette item
login/empty state
feature highlight
```

Não usar gradient em todos os botões.

---

## 22.4 Tipografia

### Fonte principal

```text
Montserrat
```

A UI passa a utilizar **Montserrat** em toda a hierarquia principal para aproximar o produto da linguagem tipográfica da Korp.

Pesos:

```text
400 Regular
500 Medium
600 SemiBold
700 Bold
800 ExtraBold
```

Escala:

```css
:root {
  --font-sans: "Montserrat", Inter, system-ui, sans-serif;
  --font-mono: "JetBrains Mono", "SFMono-Regular", Consolas, monospace;

  --text-xs:   0.75rem;
  --text-sm:   0.875rem;
  --text-base: 1rem;
  --text-lg:   1.125rem;
  --text-xl:   1.25rem;
  --text-2xl:  1.5rem;
  --text-3xl:  1.875rem;
  --text-4xl:  2.25rem;
}
```

### Uso

```text
800 -> hero / números estratégicos
700 -> page title
600 -> card title / button
500 -> table header / tabs
400 -> body
```

IDs técnicos, hashes, número de evento e trace:

```text
JetBrains Mono
```

### Angular

Preferência: self-host da fonte para evitar dependência externa em produção.

```bash
npm i @fontsource-variable/montserrat
```

```ts
// styles.ts / main stylesheet entry
import '@fontsource-variable/montserrat';
```

```css
html,
body {
  font-family: "Montserrat", system-ui, sans-serif;
}
```

---

## 22.5 Geometria

A Korp não deve virar um dashboard completamente arredondado.

Usar uma mistura:

```text
retângulos técnicos
+
raios moderados
+
recortes diagonais inspirados no logo
+
linhas de dados
```

Tokens:

```css
:root {
  --radius-xs: 4px;
  --radius-sm: 7px;
  --radius-md: 10px;
  --radius-lg: 14px;
  --radius-xl: 20px;

  --border-thin: 1px;
  --border-strong: 2px;

  --shadow-xs:
    0 1px 2px rgba(23, 45, 56, 0.05);

  --shadow-sm:
    0 4px 12px rgba(23, 45, 56, 0.08);

  --shadow-md:
    0 12px 32px rgba(23, 45, 56, 0.12);
}
```

Não usar:

```text
border-radius: 32px em tudo
shadow preta de cartoon
bordas pretas de 4px
```

---

## 22.6 Motivo visual proprietário: Korp Cut

Criar um pequeno recorte diagonal inspirado na linguagem angular do logotipo.

Exemplo:

```css
.korp-cut {
  clip-path: polygon(
    0 0,
    calc(100% - 14px) 0,
    100% 14px,
    100% 100%,
    0 100%
  );
}
```

Pode ser aplicado em:

- chip de destaque;
- header de card especial;
- CTA;
- progress indicator;
- section label.

Não aplicar em inputs ou tabelas.

---

## 22.7 Grid industrial

O site fala diretamente com indústria e operações.

Criar um background quase invisível:

```css
.industrial-grid {
  background-image:
    linear-gradient(rgba(43,72,89,.035) 1px, transparent 1px),
    linear-gradient(90deg, rgba(43,72,89,.035) 1px, transparent 1px);

  background-size: 24px 24px;
}
```

Aplicações:

```text
dashboard background
empty states
loading process panel
operation timeline
```

O grid nunca deve competir com os dados.

---

## 22.8 Componentes fundamentais

```text
korp-button
korp-icon-button
korp-card
korp-stat-card
korp-action-card
korp-input
korp-select
korp-combobox
korp-search
korp-stepper
korp-tabs
korp-status-badge
korp-table
korp-pagination
korp-dialog
korp-drawer
korp-toast
korp-tooltip
korp-skeleton
korp-empty-state
korp-error-state
korp-timeline
korp-operation-status
korp-kpi
```

Angular Aria/CDK fornece comportamento.

O HTML/CSS visual continua nosso.

---

## 22.9 Botão primário

```css
.korp-button--primary {
  min-height: 42px;

  padding-inline: 18px;

  border: 1px solid var(--korp-pink-500);
  border-radius: var(--radius-sm);

  background: var(--korp-pink-500);
  color: #fff;

  font-weight: 700;
  letter-spacing: .01em;

  box-shadow:
    0 4px 12px rgba(252, 6, 75, .18);

  transition:
    transform 140ms ease,
    box-shadow 140ms ease,
    background-color 140ms ease;
}

.korp-button--primary:hover {
  background: #E90547;

  transform: translateY(-1px);

  box-shadow:
    0 7px 18px rgba(252, 6, 75, .22);
}

.korp-button--primary:active {
  transform: translateY(0);
}
```

---

## 22.10 Botão secundário

```css
.korp-button--secondary {
  background: #fff;
  color: var(--korp-navy-800);

  border:
    1px solid var(--korp-navy-800);

  border-radius: var(--radius-sm);

  font-weight: 600;
}
```

---

## 22.11 Focus ring

Acessibilidade com identidade:

```css
:focus-visible {
  outline: 3px solid rgba(252, 6, 75, .28);
  outline-offset: 2px;
}
```

---

## 22.12 Cards

Card padrão:

```css
.korp-card {
  background: var(--surface-0);

  border:
    1px solid var(--border);

  border-radius: var(--radius-md);

  box-shadow: var(--shadow-xs);
}
```

Card KPI:

```css
.korp-kpi {
  position: relative;
  overflow: hidden;
}

.korp-kpi::before {
  content: "";

  position: absolute;
  inset: 0 auto 0 0;

  width: 4px;

  background: var(--korp-pink-500);
}
```

Isso cria identidade sem transformar o dashboard em uma landing page.

---

## 22.13 Status

Não utilizar apenas cor.

### Aberta

```text
● ABERTA
navy / blue
```

### Processando

```text
↻ PROCESSANDO
light blue
```

### Fechada

```text
✓ FECHADA
green
```

### Falha

```text
! FALHA
red
```

Exemplo:

```css
.status {
  display: inline-flex;
  align-items: center;
  gap: 6px;

  min-height: 26px;
  padding-inline: 9px;

  border-radius: 999px;

  font-size: .75rem;
  font-weight: 700;
}
```

---

## 22.14 Inputs

```css
.korp-input {
  min-height: 44px;

  padding: 0 12px;

  border:
    1px solid var(--border);

  border-radius: var(--radius-sm);

  background: #fff;

  color: var(--text-950);
}

.korp-input:hover {
  border-color: var(--korp-blue-400);
}

.korp-input:focus {
  border-color: var(--korp-pink-500);
}
```

Erro:

```text
borda vermelha
mensagem abaixo
ícone
aria-describedby
```

---

## 22.15 Sidebar

Desktop:

```text
#203B49 / #2B4859
```

Item:

```text
icon
label
```

Ativo:

```text
white text
magenta indicator de 3px
background rgba(255,255,255,.08)
```

Exemplo conceitual:

```text
┌─────────────────────────────┐
│ KORP                        │
│                             │
│ ▌ Dashboard                 │
│   Produtos                  │
│   Notas fiscais             │
│   Operações                 │
│   Auditoria                 │
│                             │
│ ─────────────────────────── │
│   Sistema saudável      ●   │
└─────────────────────────────┘
```

---

## 22.16 Header / topbar

Visual limpo.

```text
breadcrumb
page title
global search
system health
profile
```

Evitar header enorme.

Pode existir uma linha superior de `3px` com `--gradient-korp`.

---

## 22.17 Tabelas corporativas

As tabelas são parte central do ERP.

Regras:

```text
row height: 48-52px
sticky header
zebra extremamente sutil
hover state
alignment correto de números
tabular numerals
server-side pagination
column visibility
```

Valores:

```css
.money,
.number {
  font-variant-numeric:
    tabular-nums;
}
```

Headers:

```text
Montserrat 600
12-13px
uppercase opcional apenas em labels curtas
```

---

## 22.18 Gráficos

Não fazer gráficos cartoon.

Usar:

```text
navy
light blue
magenta como highlight
neutros
```

Exemplo:

```text
Historical data -> Korp Blue
Current period  -> Korp Navy
Highlight       -> Korp Pink
```

Grid lines:

```text
#E4EBEF
```

---

## 22.19 Ícones

Direção:

```text
outline
1.75px-2px
geometria limpa
cantos levemente arredondados
```

Pode usar:

```text
Lucide
```

como base, desde que centralizada por wrappers próprios:

```html
<korp-icon name="file-text" />
```

Ícones especiais da marca podem ser SVG autoral.

---

## 22.20 Assets

```text
public/assets/
├── brand/
│   ├── korp-mark.svg
│   ├── korp-logo.svg
│   └── viasoft-mark.svg
│
├── patterns/
│   ├── industrial-grid.svg
│   ├── korp-lines.svg
│   └── diagonal-cut.svg
│
├── illustrations/
│   ├── invoice-processing.svg
│   ├── inventory.svg
│   ├── system-offline.svg
│   ├── empty-invoices.svg
│   └── success.svg
│
└── icons/
```

### Observação de marca

Para o desafio, utilizar visual inspirado/alinhado à Korp.

Não apresentar o projeto como produto oficial da empresa.

---

## 22.21 Tailwind mapping

```css
@theme {
  --color-korp-navy: #2B4859;
  --color-korp-navy-dark: #203B49;
  --color-korp-pink: #FC064B;
  --color-korp-blue: #8CB2CA;
}
```

Exemplo:

```html
<button
  class="
    rounded-[7px]
    bg-korp-pink
    px-4 py-2.5
    font-semibold
    text-white
    transition
    hover:-translate-y-px
  "
>
  Emitir nota
</button>
```

Mas tokens e componentes continuam a ser a fonte da verdade.

---

## 22.22 Regra criativa

A originalidade não virá de um mascote/cartoon.

Virá de:

```text
Korp Cut
industrial grid
magenta micro-accent
dados muito bem apresentados
timelines de operação
motion de fluxo
diagramas técnicos
status ricos
microinterações
```

O resultado esperado é:

```text
"Korp poderia ter feito essa tela"
```

e não:

```text
"template de dashboard pintado de rosa"
```

---

# 23. Responsividade

## Desktop

```text
sidebar 240px
content fluid
right contextual panel
```

## Tablet

```text
sidebar compact
cards 2 colunas
form full width
```

## Mobile

Redesenhar, não esmagar desktop:

```text
bottom navigation
single column
full-screen dialogs
stepper compacto
sticky CTA
```

Tabela vira card:

```text
╭─────────────────────────╮
│ #000123        EMITIDA  │
│ Mercado Bom Preço       │
│ R$ 1.250,00             │
│ 22/05 10:32          →  │
╰─────────────────────────╯
```

---

# 24. Motion e linguagem visual Korp

Animação continua importante, mas deixa de ser personagem/cartoon.

A linguagem passa a representar:

```text
fluxo
máquina
processamento
sincronização
rastreabilidade
dados
```

## 24.1 Motion tokens

```css
:root {
  --motion-fast: 120ms;
  --motion-base: 180ms;
  --motion-slow: 280ms;

  --ease-standard:
    cubic-bezier(.2, .8, .2, 1);

  --ease-emphasized:
    cubic-bezier(.16, 1, .3, 1);
}
```

---

## 24.2 Microinterações

Botão:

```text
hover -> translateY(-1px)
active -> translateY(0)
```

Card:

```text
hover
 -> border blue
 -> subtle shadow
```

Tab:

```text
indicator magenta desliza
```

Status:

```text
PROCESSING
 -> linha/pulso horizontal
```

---

## 24.3 Fechamento da nota

A progress UI pode parecer uma linha industrial em movimento:

```text
Solicitação
     ●━━━━━━━━●━━━━━━━━○━━━━━━━━○
              │
           Estoque
```

Depois:

```text
Solicitação
     ●━━━━━━━━●━━━━━━━━●━━━━━━━━○
                         │
                      Faturamento
```

Final:

```text
●━━━━━━━━●━━━━━━━━●━━━━━━━━●
                          ✓
```

Usar Korp Pink no estágio atual.

Etapas concluídas ficam navy.

---

## 24.4 Processing indicator

Evitar spinner genérico quando o processo possuir etapas conhecidas.

Preferir:

```text
timeline
progress line
operation status
event log
```

Spinner fica reservado a operações muito curtas.

---

## 24.5 Page transitions

Para entrada:

```text
opacity: 0 -> 1
translateY: 4px -> 0
180ms
```

Nada de zoom exagerado.

---

## 24.6 Skeleton

Skeleton alinhado à geometria do produto:

```text
light blue/neutral
horizontal shimmer sutil
```

Sem efeito forte.

---

## 24.7 Rive

Rive deixa de ser dependência central.

Pode ser utilizado opcionalmente para:

```text
ilustração técnica de fluxo
empty state de integração
sistema offline
visualização de processamento
```

Se não agregar informação:

```text
SVG + CSS
```

é preferível.

---

## 24.8 Reduced motion

```css
@media (prefers-reduced-motion: reduce) {
  *,
  *::before,
  *::after {
    scroll-behavior: auto !important;
    animation-duration: 1ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: 1ms !important;
  }
}
```

O sistema continua compreensível sem animação.

---

# 25. Signals + RxJS

## Signals

Usar para:

```text
UI state
selected invoice
filters
drawer state
local loading
computed state
```

## RxJS

Usar para:

```text
HTTP
SSE wrappers
retry
timeouts
debounced search
cancelamento
combinação de streams
```

Exemplo:

```ts
readonly query = signal('');
readonly selectedStatus = signal<InvoiceStatus | null>(null);
readonly normalizedQuery = computed(() => this.query().trim().toLowerCase());
```

Search:

```ts
searchControl.valueChanges.pipe(
  debounceTime(250),
  distinctUntilChanged(),
  switchMap(query => this.api.search(query))
);
```

---

# 26. Fluxos da UI

## Dashboard

Cards:

```text
Notas Abertas
Notas Fechadas
Processando
Produtos com estoque baixo
```

Ações:

```text
Emitir Nota
Cadastrar Produto
Notas
Produtos
```

## Nova nota

```text
1 Dados
2 Produtos
3 Revisão
4 Concluir
```

## Fechamento

```text
[ FECHAR E IMPRIMIR ]
```

Fluxo:

```text
confirmar
 -> 202
 -> progress sheet
 -> SSE
 -> success
```

Estados:

```text
Preparando...
Solicitando estoque...
Estoque confirmado...
Finalizando...
Pronta!
```

---

# 27. Acessibilidade

Meta:

```text
WCAG AA
```

Implementar:

- foco visível;
- teclado;
- labels;
- `aria-live` para progresso;
- contraste;
- status não baseado só em cor;
- targets confortáveis;
- reduced motion;
- semântica de tabela;
- dialogs com focus trap;
- feedback associado ao input.

---

# 28. Performance frontend

Usar:

```text
standalone
zoneless
Signals
OnPush
lazy routes
@defer
```

Lazy load:

```text
Rive
relatórios
preview pesado
páginas secundárias
```

Assets:

- SVG otimizado;
- sprite para ícones repetidos;
- evitar PNG para doodles simples.

Fontes:

- poucos pesos;
- `font-display: swap`;
- preload apenas do crítico.

Budget inicial sugerido:

```text
initial JS < 300 KB gzip
route chunk < 150 KB gzip
```

Ajustar com medição real.

Para listas enormes: paginação server-side e, se necessário, virtualização.

---

# 29. Performance backend

Performance é medir, não adicionar biblioteca aleatória.

## SLOs de laboratório

Exemplo inicial:

```text
GET simples p95 < 100 ms
POST CRUD p95 < 150 ms
close acceptance p95 < 150 ms
5xx < 0.1% em carga estável
```

A Saga tem métrica separada de duração total.

## Go

- limitar goroutines;
- reaproveitar `http.Client`;
- deadlines/context;
- evitar reflexão desnecessária;
- não usar `sync.Pool` sem benchmark;
- `pprof` antes de micro-otimizar.

## PostgreSQL pool

Configurar:

```text
MaxConns
MinConns
MaxConnLifetime
MaxConnIdleTime
HealthCheckPeriod
```

## Queries

- índices por workload;
- `EXPLAIN ANALYZE`;
- evitar N+1;
- batching;
- cursor pagination;
- selecionar só colunas necessárias.

Cursor:

```sql
WHERE (created_at, id) < ($cursorTime, $cursorId)
ORDER BY created_at DESC, id DESC
LIMIT 50;
```

Evitar `OFFSET` gigante.

## Cache

Não usar Redis só para parecer corporativo.

Cache apropriado para:

- configurações;
- metadados;
- referências.

Saldo do estoque continua no PostgreSQL como fonte da verdade.

---

# 30. Compressão e edge

Para “compressão flash”, usar **compressão HTTP rápida e mensurada**.

Escolha:

```text
Caddy
```

Config:

```caddyfile
encode zstd gzip
```

Comprimir:

```text
JS
CSS
HTML
JSON
SVG
```

Evitar recomprimir:

```text
jpg
png
webp
zip
pdf já comprimido
```

## Static caching

Assets Angular com hash:

```http
Cache-Control: public, max-age=31536000, immutable
```

`index.html`:

```http
Cache-Control: no-cache
```

## API

- compressão apenas acima de tamanho mínimo;
- ETag onde fizer sentido;
- no-store para dados sensíveis/dinâmicos;
- keep-alive;
- HTTP/2 via edge.

---

# 31. Segurança

Ideal same-origin:

```text
https://app.exemplo.com/
https://app.exemplo.com/api/*
```

Headers:

```text
Content-Security-Policy
X-Content-Type-Options
Referrer-Policy
Permissions-Policy
```

Também:

- limite de body;
- timeouts;
- rate limit;
- validação backend;
- não logar tokens/secrets;
- não expor stack trace.

Auth ampliada:

```text
OIDC
ADMIN
BILLING
INVENTORY
VIEWER
```

Pode ficar para depois do core.

---

# 32. Observabilidade

## OpenTelemetry

Instrumentar:

```text
HTTP
use cases
PostgreSQL
RabbitMQ publish
RabbitMQ consume
FiscalGateway
```

Propagar:

```text
traceparent
correlation_id
causation_id
```

## Logs

Go `slog` JSON:

```json
{
  "level": "INFO",
  "service": "billing",
  "trace_id": "...",
  "request_id": "...",
  "invoice_id": "...",
  "event_id": "...",
  "message": "invoice closed"
}
```

## Métricas

```text
http_requests_total
http_request_duration_seconds
outbox_pending_total
outbox_publish_latency
consumer_processing_duration
consumer_retries_total
dlq_messages_total
invoice_created_total
invoice_closed_total
invoice_close_failed_total
stock_rejected_total
invoice_close_duration_seconds
```

Dashboards:

1. API Health
2. PostgreSQL
3. RabbitMQ
4. Invoice Saga
5. Outbox
6. Business KPIs

---

# 33. Testes

Pirâmide:

```text
            E2E
        Integration
     Application tests
       Domain unit
```

## Domain

```text
close closed invoice -> error
invoice without items -> error
quantity <= 0 -> error
```

## Repository

PostgreSQL real em container.

## Messaging

RabbitMQ real em teste de integração.

Validar:

```text
publish
consume
ack
retry
dedupe
DLQ
```

## Concorrência

50 operações concorrentes contra:

```text
balance = 1
```

Assert:

```text
exatamente 1 sucesso
saldo final = 0
nunca negativo
```

## Idempotência

Mesmo request 100 vezes:

```text
1 stock movement
1 close
mesma resposta lógica
```

## Angular

Vitest:

- components;
- stores;
- validation;
- mapping.

## E2E

Playwright:

```text
create product
create invoice
add item
close invoice
watch progress
print
verify closed
verify stock decreased
```

---

# 34. Chaos / failure testing

## Caso A — Inventory offline

```bash
docker compose stop inventory-api inventory-worker
```

Solicitar fechamento.

Esperado:

```text
202
processing
evento aguardando
```

Depois:

```bash
docker compose start inventory-api inventory-worker
```

Esperado:

```text
consumer processa
nota fecha
UI recebe SSE
```

## Caso B — RabbitMQ offline

Outbox permanece persistido.

Quando Rabbit volta:

```text
publisher envia pendências
```

## Caso C — consumer cai após commit e antes do ACK

RabbitMQ redelivery.

Inbox detecta duplicata.

Sem efeito duplicado.

---

# 35. Load testing

Ferramenta:

```text
k6
```

Perfis:

```text
Smoke: 1-5 VUs / 30s
Baseline: 50 VUs / 5min
Stress: 50 -> 100 -> 250 -> 500
Spike: 50 -> 500 -> 50
Soak: carga moderada / 30-60min
```

Cenários:

```text
GET products
GET invoices
POST invoices
close invoices
concurrent stock
```

Medir:

```text
RPS
p50
p95
p99
error rate
CPU
RAM
GC
DB pool wait
queue depth
outbox lag
```

Não afirmar “aguenta X milhões” sem benchmark reproduzível.

---

# 36. CI/CD

Pull request:

```text
frontend lint
frontend unit
frontend build
backend fmt
backend vet
staticcheck
govulncheck
backend unit
integration tests
race tests
OpenAPI validation
AsyncAPI validation
Docker build
```

Quality gates falham em:

```text
format inválido
lint
test fail
race
contract invalid
migration invalid
build fail
```

---

# 37. Docker Compose

Containers:

```text
web
caddy
billing-api
billing-worker
inventory-api
inventory-worker
billing-db
inventory-db
rabbitmq
otel-collector
prometheus
grafana
tempo
```

Workers podem usar a mesma imagem:

```yaml
billing-api:
  image: nfzin/billing
  command: ["/app/billing", "api"]

billing-worker:
  image: nfzin/billing
  command: ["/app/billing", "worker"]
```

---

# 38. Configuração

```text
APP_ENV
HTTP_ADDR
DATABASE_URL
RABBITMQ_URL
RABBITMQ_EXCHANGE
OTEL_EXPORTER_OTLP_ENDPOINT
LOG_LEVEL
```

Não espalhar `os.Getenv`.

```go
type Config struct {
    HTTP      HTTPConfig
    DB        DatabaseConfig
    Rabbit    RabbitConfig
    Telemetry TelemetryConfig
}
```

Validar startup e falhar cedo.

---

# 39. Convenções

## Go

```text
gofmt
go vet
staticcheck
golangci-lint
go test
go test -race
govulncheck
```

## Angular

```text
strict TypeScript
ESLint
Prettier
Vitest
Playwright
```

## Commits

```text
feat:
fix:
refactor:
test:
docs:
perf:
build:
ci:
```

Preferência por trunk-based com branches curtas.

---

# 40. ADRs

Criar:

```text
ADR-001 Use database per service
ADR-002 Use RabbitMQ
ADR-003 Use quorum queues
ADR-004 Use Transactional Outbox
ADR-005 Use Inbox deduplication
ADR-006 Use Saga for invoice closing
ADR-007 Use OpenAPI-first contracts
ADR-008 Use AsyncAPI for events
ADR-009 Use Angular Aria + custom design system
ADR-010 Use SSE for operation progress
ADR-011 Use Caddy + zstd/gzip
ADR-012 Keep real fiscal integration behind gateway
```

Template:

```md
# ADR-003: Quorum queues

## Status
Accepted

## Context
...

## Decision
...

## Consequences
Positive:
...
Negative:
...
```

---

# 41. Roadmap de implementação

## Fase 0 — Specs

- [ ] glossary
- [ ] architecture overview
- [ ] create-product spec
- [ ] create-invoice spec
- [ ] close-invoice spec
- [ ] failure spec
- [ ] OpenAPI
- [ ] AsyncAPI
- [ ] ADRs principais

## Fase 1 — Infra mínima

- [ ] monorepo
- [ ] Docker Compose
- [ ] PostgreSQL x2
- [ ] RabbitMQ
- [ ] Caddy
- [ ] healthchecks

## Fase 2 — Inventory core

- [ ] Product domain
- [ ] repository port
- [ ] PostgreSQL adapter
- [ ] create product
- [ ] list products
- [ ] atomic stock consumption
- [ ] stock ledger
- [ ] concurrency tests

## Fase 3 — Billing core

- [ ] Invoice domain
- [ ] invoice items
- [ ] sequence
- [ ] CRUD
- [ ] close command
- [ ] idempotency

## Fase 4 — Messaging

- [ ] Rabbit connection manager
- [ ] topology
- [ ] publisher confirms
- [ ] outbox
- [ ] inbox
- [ ] consumer
- [ ] retry
- [ ] DLQ
- [ ] Saga

## Fase 5 — Angular shell

- [ ] layout
- [ ] routes
- [ ] API layer
- [ ] Signals
- [ ] RxJS
- [ ] error interceptor

## Fase 6 — Design system Korp

- [ ] tokens
- [ ] Montserrat self-hosted
- [ ] button
- [ ] card
- [ ] input
- [ ] select
- [ ] tabs
- [ ] badge
- [ ] table
- [ ] dialog
- [ ] toast
- [ ] skeleton

## Fase 7 — Screens

- [ ] dashboard
- [ ] products
- [ ] invoice list
- [ ] create invoice
- [ ] invoice detail
- [ ] preview
- [ ] system status

## Fase 8 — Motion

- [ ] SVG patterns / Korp Cut / industrial grid
- [ ] animate.enter/leave
- [ ] microinteractions Korp
- [ ] Rive opcional para ilustração técnica
- [ ] processing timeline / operation states
- [ ] reduced motion

## Fase 9 — SSE

- [ ] operation stream backend
- [ ] Angular EventSource wrapper
- [ ] state sync
- [ ] reconnect
- [ ] fallback polling

## Fase 10 — Observability

- [ ] slog
- [ ] OTEL traces
- [ ] metrics
- [ ] collector
- [ ] Grafana
- [ ] Tempo
- [ ] dashboards

## Fase 11 — Quality

- [ ] domain tests
- [ ] integration
- [ ] messaging integration
- [ ] concurrency
- [ ] idempotency
- [ ] Playwright
- [ ] accessibility
- [ ] load test
- [ ] chaos test

## Fase 12 — Performance

- [ ] pprof
- [ ] DB explain
- [ ] bundle analysis
- [ ] zstd/gzip
- [ ] immutable static caching
- [ ] cursor pagination
- [ ] benchmark report

---

# 42. Definition of Done

Uma feature só está pronta quando:

- [ ] spec atualizada;
- [ ] domínio correto;
- [ ] API/event contract atualizado;
- [ ] validação;
- [ ] erros tipados;
- [ ] unit tests;
- [ ] integration tests relevantes;
- [ ] logs estruturados;
- [ ] trace;
- [ ] métricas críticas;
- [ ] documentação;
- [ ] UI loading;
- [ ] UI empty state;
- [ ] UI error state;
- [ ] keyboard;
- [ ] mobile;
- [ ] reduced motion;
- [ ] CI verde.

---

# 43. Roteiro da apresentação

## Produto

Mostrar:

- dashboard;
- identidade visual alinhada à Korp;
- responsividade;
- microinterações.

## Fluxo funcional

```text
cadastrar produto
criar nota
adicionar produtos
fechar
acompanhar progresso
imprimir
```

## Angular

Explicar:

```text
Standalone
Signals
RxJS
HttpClient
Angular Aria
design system próprio
native animations
```

## Backend

```text
Clean Architecture
ports/adapters
domain sem framework
PostgreSQL
sqlc
```

## Microsserviços

```text
Billing
Inventory
```

## RabbitMQ

```text
exchange
quorum queues
outbox
inbox
publisher confirms
manual ack
DLQ
```

## Concorrência

```text
saldo 1
duas operações simultâneas
=> 1 success / 1 reject / saldo 0
```

## Idempotência

Mesmo fechamento várias vezes:

```text
1 movimento de estoque
```

## Falha

```text
docker compose stop inventory-api inventory-worker
```

Mostrar processamento e recuperação depois do restart.

## Observabilidade

Mostrar trace:

```text
HTTP
 -> Billing
 -> RabbitMQ
 -> Inventory
 -> PostgreSQL
 -> RabbitMQ
 -> Billing
```

## Performance

Mostrar k6 + pprof + métricas.

---

# 44. Anti-patterns

```text
❌ compartilhar tabela entre microsserviços
❌ chamada REST em cadeia para tudo
❌ transação distribuída fake
❌ publish crítico sem outbox
❌ ACK antes do commit
❌ consumidor sem idempotência
❌ retry infinito
❌ queue sem DLQ
❌ goroutine sem limite
❌ DB pool gigante
❌ cache como fonte da verdade do saldo
❌ OFFSET infinito
❌ logging de tudo
❌ Material/PrimeNG apenas recolorido sem linguagem própria
❌ PNG para todos os assets
❌ animação sem reduced-motion
❌ spinner genérico em todo lugar
❌ tabela desktop esmagada no mobile
❌ prometer RPS sem benchmark
```

---

# 45. Arquitetura final resumida

```text
                        ┌─────────────────────┐
                        │      Angular 22     │
                        │ Signals + RxJS      │
                        │ Angular Aria        │
                        │ Korp Design System  │
                        │ SVG + Rive          │
                        └──────────┬──────────┘
                                   │
                          HTTP / SSE
                                   │
                        ┌──────────▼──────────┐
                        │       Caddy         │
                        │ zstd / gzip / cache │
                        └───────┬───────┬─────┘
                                │       │
                    ┌───────────┘       └────────────┐
                    │                                │
          ┌─────────▼─────────┐           ┌──────────▼─────────┐
          │  Billing Service  │           │ Inventory Service  │
          │       Go          │           │        Go           │
          │ Clean Arch        │           │ Clean Arch          │
          │ Saga              │           │ Atomic Stock        │
          │ Outbox/Inbox      │           │ Ledger              │
          └──────┬─────┬──────┘           └──────┬─────┬───────┘
                 │     │                         │     │
                 │     └──────────┐   ┌──────────┘     │
                 │                │   │                │
          ┌──────▼─────┐       ┌──▼───▼──┐      ┌─────▼──────┐
          │ Billing DB │       │ RabbitMQ│      │Inventory DB│
          │ PostgreSQL │       │ Quorum  │      │ PostgreSQL │
          └────────────┘       │ DLQ     │      └────────────┘
                               └────┬────┘
                                    │
                          ┌─────────▼─────────┐
                          │ OpenTelemetry     │
                          │ Prometheus        │
                          │ Grafana / Tempo   │
                          └───────────────────┘
```

---

# 46. Ordem de prioridade

Se o prazo apertar:

```text
1. regras corretas
2. arquitetura correta
3. concorrência + idempotência
4. falha recuperável
5. UI forte
6. RabbitMQ/outbox
7. testes
8. observabilidade
9. performance medida
10. extras
```

A meta é combinar:

```text
correção
+
engenharia
+
identidade visual
+
performance verificável
```

---

# 47. Referências técnicas oficiais / primárias

## Angular

- Angular Signals: https://angular.dev/guide/signals
- Angular HTTP Client: https://angular.dev/guide/http
- Angular Aria: https://angular.dev/guide/aria/overview
- Angular animations: https://angular.dev/guide/animations
- Angular roadmap: https://angular.dev/roadmap

## Go

- Go 1.26 release notes: https://go.dev/doc/go1.26
- Go release history: https://go.dev/doc/devel/release

## RabbitMQ

- Quorum queues: https://www.rabbitmq.com/docs/quorum-queues
- Publisher confirms / consumer acknowledgements: https://www.rabbitmq.com/docs/confirms
- Dead Letter Exchanges: https://www.rabbitmq.com/docs/dlx
- TTL: https://www.rabbitmq.com/docs/ttl
- Go AMQP client: https://github.com/rabbitmq/amqp091-go

## PostgreSQL

- Concurrency control: https://www.postgresql.org/docs/current/mvcc.html

## Contratos

- OpenAPI: https://spec.openapis.org/oas/
- AsyncAPI: https://www.asyncapi.com/docs/reference/specification/latest

## Data layer Go

- sqlc: https://docs.sqlc.dev/
- goose: https://pressly.github.io/goose/

## Observabilidade

- OpenTelemetry Go: https://opentelemetry.io/docs/languages/go/

## Edge / compressão

- Caddy encode: https://caddyserver.com/docs/caddyfile/directives/encode

## Fiscal brasileiro

- Portal NF-e: https://www.nfe.fazenda.gov.br/
- Documentação atual NFS-e Nacional: https://www.gov.br/nfse/pt-br/biblioteca/documentacao-tecnica/documentacao-atual

---

# 48. Próximos arquivos recomendados

Depois deste blueprint:

```text
ARCHITECTURE.md
DESIGN_SYSTEM.md
EVENT_CATALOG.md
API.md
FAILURE_MODES.md
PERFORMANCE.md

contracts/openapi/openapi.yaml
contracts/asyncapi/asyncapi.yaml

specs/features/create-product.md
specs/features/create-invoice.md
specs/features/close-invoice.md
```

O ideal é que a implementação passe a ser guiada por esses documentos, e não por decisões improvisadas dentro dos handlers.

---

# 49. Operating Model do projeto

Esta seção define **como o projeto é desenvolvido**, não apenas como ele é arquitetado.

O fluxo oficial é:

```text
ideia
  ↓
spec
  ↓
review
  ↓
ADR/contrato quando necessário
  ↓
issue
  ↓
branch GitFlow
  ↓
testes primeiro nos pontos críticos
  ↓
implementação
  ↓
observabilidade
  ↓
PR
  ↓
CI
  ↓
review
  ↓
merge
  ↓
release
  ↓
medição
```

A arquitetura não pode existir apenas no `README`.

Toda decisão importante precisa ser verificável por pelo menos um destes elementos:

```text
spec
teste
contrato
migration
telemetria
benchmark
ADR
```

## 49.1 Hierarquia das fontes de verdade

Quando houver conflito:

```text
1. requisito explícito do desafio
2. invariant de domínio aprovado
3. spec aprovada
4. ADR aceita
5. OpenAPI / AsyncAPI
6. código
7. comentários
```

Código divergente da spec significa:

```text
bug ou spec desatualizada
```

Nunca resolver divergência silenciosamente.

## 49.2 Non-negotiables

O projeto NÃO deve terminar com:

```text
Angular -> REST simples -> um banco compartilhado
```

Os seguintes itens fazem parte da implementação-alvo:

- Angular com design system Korp próprio;
- responsividade real;
- motion funcional;
- Billing Service;
- Inventory Service;
- database per service;
- PostgreSQL;
- concorrência segura;
- idempotência;
- RabbitMQ no workflow distribuído;
- Transactional Outbox;
- Transactional Inbox;
- retry controlado;
- DLQ;
- Saga;
- SSE de progresso;
- audit trail;
- stock ledger;
- structured logging;
- tracing;
- métricas;
- testes automatizados;
- failure testing;
- load testing;
- CI/CD;
- documentação SDD;
- GitFlow disciplinado.

Se o prazo impedir tudo, a priorização está na seção de roadmap. Não sacrificar **correção do domínio** para adicionar observabilidade bonita ou tecnologia ornamental.

---

# 50. Domínio SDD — Spec-Driven Development

Neste projeto:

```text
SDD = Spec-Driven Development
```

A spec não é documentação posterior.

A spec é um **artefato executável de planejamento** que precede a implementação.

## 50.1 Objetivos do SDD

SDD deve garantir:

- intenção explícita;
- regras de negócio conhecidas antes do código;
- contratos estáveis;
- cenários de erro pensados antecipadamente;
- implementação paralela sem ambiguidade;
- facilidade para agentes de IA;
- rastreabilidade;
- menos decisões improvisadas em handlers;
- revisão técnica antes do custo de implementação.

## 50.2 Domínios de especificação

```text
/specs
├── product/
│   ├── vision.md
│   ├── glossary.md
│   └── business-rules.md
│
├── architecture/
│   ├── system-context.md
│   ├── containers.md
│   ├── runtime-flows.md
│   ├── failure-modes.md
│   └── performance-model.md
│
├── features/
│   ├── billing/
│   ├── inventory/
│   └── frontend/
│
├── contracts/
│   ├── openapi.yaml
│   ├── asyncapi.yaml
│   └── schemas/
│
├── adr/
│
└── quality/
    ├── test-strategy.md
    ├── observability.md
    ├── accessibility.md
    └── performance.md
```

## 50.3 Identidade de uma spec

Padrão:

```text
SPEC-{DOMAIN}-{NUMBER}
```

Exemplos:

```text
SPEC-INV-001 Create Product
SPEC-INV-002 Consume Stock
SPEC-BIL-001 Create Invoice
SPEC-BIL-002 Close Invoice
SPEC-WEB-001 Invoice Creation UI
SPEC-OPS-001 Failure Recovery
```

## 50.4 Estados da spec

```text
DRAFT
  ↓
REVIEW
  ↓
APPROVED
  ↓
IMPLEMENTING
  ↓
VALIDATING
  ↓
DONE
```

Opcional:

```text
SUPERSEDED
REJECTED
```

## 50.5 Cabeçalho padrão

```yaml
id: SPEC-BIL-002
title: Close Invoice
status: APPROVED
owner: billing
depends_on:
  - SPEC-INV-002
contracts:
  - POST /api/v1/invoices/{id}/close
events:
  - billing.invoice.close-requested.v1
  - inventory.stock-consumed.v1
  - inventory.stock-rejected.v1
adrs:
  - ADR-003
  - ADR-004
```

## 50.6 Template obrigatório de feature

```md
# SPEC-BIL-002 — Close Invoice

## Context

Por que a feature existe.

## Goal

Resultado de negócio.

## Non-goals

O que propositalmente não será resolvido.

## Actors

Quem inicia e quem participa.

## Preconditions

Pré-condições.

## Domain invariants

Regras que nunca podem ser violadas.

## Command / Query

Entrada do sistema.

## HTTP Contract

Método, path, headers e respostas.

## Event Contract

Eventos produzidos/consumidos.

## State transitions

Mudanças de estado permitidas.

## Data changes

Entidades/tabelas afetadas.

## Failure modes

Erros permanentes e transitórios.

## Idempotency

Como duplicidade é tratada.

## Concurrency

Como corrida é evitada.

## Observability

Logs, traces e métricas.

## Security

Validações e permissões.

## UX states

idle/loading/success/error/retry.

## Acceptance Criteria

Given / When / Then.

## Test Plan

Unit/integration/E2E/load/chaos necessários.

## Rollback / Migration

Riscos de deploy.
```

## 50.7 Acceptance criteria

Utilizar Given / When / Then.

Exemplo:

```gherkin
Given um produto com saldo 1
And duas notas abertas solicitando uma unidade
When os dois consumos forem processados concorrentemente
Then apenas um consumo deve ser confirmado
And o outro deve ser rejeitado por falta de estoque
And o saldo final deve ser 0
And nunca pode existir saldo negativo
```

## 50.8 Spec first

Uma feature relevante só entra em código após:

```text
spec >= APPROVED
```

Exceção:

```text
hotfix de incidente
```

Mesmo hotfix precisa ganhar uma spec retroativa/ADR curta antes de ser considerado concluído.

## 50.9 Traceability

Cada implementação deve permitir seguir:

```text
SPEC
  ↓
GitHub Issue
  ↓
branch
  ↓
commits
  ↓
PR
  ↓
tests
  ↓
OpenAPI/AsyncAPI
  ↓
release
  ↓
telemetry
```

Exemplo:

```text
SPEC-BIL-002
ISSUE #42
feature/SPEC-BIL-002-close-invoice
PR #51
v0.4.0
metric invoice_close_duration_seconds
```

## 50.10 Mudança de regra

Nunca alterar uma regra profunda apenas dentro do código.

Fluxo:

```text
mudança solicitada
  ↓
alterar spec
  ↓
review
  ↓
se impacto arquitetural -> ADR
  ↓
alterar contratos
  ↓
implementar
```

## 50.11 SDD + IA

Antes de pedir para IA implementar:

```text
1. apontar SPEC
2. apontar ADRs
3. apontar contratos
4. limitar escopo
5. listar invariants
6. exigir testes
```

Prompt operacional recomendado:

```text
Implemente SPEC-BIL-002.
Não altere contratos fora da spec.
Preserve os invariants.
Siga ADR-003 e ADR-004.
Atualize testes.
Não adicione dependências sem justificar.
Não altere outro bounded context diretamente.
```

---

# 51. Domínio GitFlow

O repositório seguirá **GitFlow controlado**, adequado a um projeto que quer demonstrar disciplina de engenharia e releases reproduzíveis.

## 51.1 Branches permanentes

```text
main
develop
```

### `main`

Representa:

```text
código liberável / releases
```

Regras:

- protegida;
- sem push direto;
- somente PR;
- release/hotfix;
- tag de versão;
- CI obrigatoriamente verde.

### `develop`

Representa:

```text
integração da próxima versão
```

Features entram em `develop`.

## 51.2 Feature branches

Origem:

```text
develop
```

Padrão:

```text
feature/{SPEC-ID}-{slug}
```

Exemplos:

```text
feature/SPEC-INV-001-create-product
feature/SPEC-BIL-002-close-invoice
feature/SPEC-WEB-004-invoice-timeline
```

Branches devem ser:

- curtas;
- pequenas;
- ligadas a uma spec/issue;
- removidas após merge.

## 51.3 Release branches

Quando `develop` contém tudo de uma versão:

```text
release/0.4.0
```

Permitido nessa branch:

- correções;
- documentação;
- version bump;
- ajustes de release;
- migration final;
- changelog.

Não iniciar nova feature.

Ao concluir:

```text
release -> main
tag v0.4.0
release -> develop
```

## 51.4 Hotfix

Origem:

```text
main
```

Padrão:

```text
hotfix/0.4.1
```

ou, se vinculado:

```text
hotfix/SPEC-BIL-009-duplicate-stock-decrement
```

Depois:

```text
hotfix -> main
tag
hotfix -> develop
```

## 51.5 Tipos auxiliares

Para mudanças pequenas que ainda precisam de PR:

```text
fix/
perf/
refactor/
docs/
test/
chore/
ci/
```

Por exemplo:

```text
perf/SPEC-OPS-004-outbox-batching
```

## 51.6 Conventional Commits

Padrão:

```text
feat:
fix:
perf:
refactor:
test:
docs:
build:
ci:
chore:
```

Com escopo:

```text
feat(billing): implement invoice close command
fix(inventory): prevent duplicate stock movement
perf(outbox): publish events in bounded batches
test(inventory): add concurrent consumption scenario
docs(sdd): approve SPEC-BIL-002
```

## 51.7 Referência da spec no commit

Quando aplicável:

```text
feat(billing): implement close workflow

Refs: SPEC-BIL-002
```

## 51.8 PR title

```text
feat(billing): close invoice workflow [SPEC-BIL-002]
```

## 51.9 Template de PR

```md
## Spec

SPEC-BIL-002

## What

Resumo.

## Why

Motivação.

## Architecture

ADRs afetadas.

## Contracts

OpenAPI / AsyncAPI alterados?

## Database

Migration?

## Failure Modes

Quais cenários falhos foram tratados?

## Tests

- unit
- integration
- concurrency
- E2E

## Observability

Logs / metrics / traces.

## UI

Desktop / tablet / mobile / accessibility.

## Evidence

Screenshots / benchmark / trace.

## Checklist

- [ ] CI verde
- [ ] spec atualizada
- [ ] sem secrets
- [ ] migration revisada
- [ ] backward compatibility avaliada
```

## 51.10 Estratégia de merge

### Feature -> develop

Preferência:

```text
Squash Merge
```

Motivo:

- PR vira unidade lógica;
- histórico principal permanece limpo;
- commits intermediários podem ser experimentais.

### Release / Hotfix

Preferência:

```text
merge commit / --no-ff
```

para preservar a fronteira explícita da release.

## 51.11 Versionamento

Semantic Versioning:

```text
MAJOR.MINOR.PATCH
```

Durante o desafio:

```text
v0.1.0
v0.2.0
v0.3.0
...
v1.0.0
```

Sugestão:

```text
v0.1.0 core domain
v0.2.0 persistence
v0.3.0 messaging
v0.4.0 Angular core
v0.5.0 Korp design system
v0.6.0 observability
v0.7.0 quality/performance
v1.0.0 submission
```

## 51.12 Proteção de branch

`main` e `develop`:

- PR obrigatório;
- CI obrigatório;
- branch up-to-date;
- sem force push;
- sem delete;
- secret scanning;
- review obrigatório quando possível.

## 51.13 Migrations no GitFlow

Migration publicada nunca deve ser editada retroativamente.

Errado:

```text
alterar 0005_create_invoice.sql depois da release
```

Certo:

```text
0006_fix_invoice_constraint.sql
```

## 51.14 GitFlow + SDD

A branch nasce da spec:

```text
SPEC-BIL-002
      ↓
feature/SPEC-BIL-002-close-invoice
      ↓
PR
      ↓
develop
```

Isso reduz branches sem contexto.

---

# 52. Política RabbitMQ e mensageria

## 52.1 Decisão

**Sim, RabbitMQ faz sentido neste projeto.**

Mas apenas nos fluxos que realmente ganham com desacoplamento, resiliência e retry.

### HTTP síncrono

Continuam via REST:

```text
GET product
POST product
GET invoice
POST invoice
pesquisa
filtros
dashboard
```

### Assíncrono

RabbitMQ participa de:

```text
close invoice
consume stock
resultado de estoque
auditoria assíncrona
processamento de documento futuro
integração fiscal futura
```

## 52.2 Motivo

O desafio exige:

```text
Billing Service
Inventory Service
falha recuperável
```

O fechamento da nota cruza bounded contexts.

RabbitMQ permite:

```text
Billing registra intenção
Inventory pode estar temporariamente offline
mensagem permanece durável
Inventory retorna
workflow continua
```

## 52.3 Topologia

Exchange:

```text
nfzin.events
type = topic
durable = true
```

Routing keys:

```text
billing.invoice.close-requested.v1
inventory.stock-consumed.v1
inventory.stock-rejected.v1
billing.invoice-closed.v1
billing.invoice-close-failed.v1
```

Queues:

```text
inventory.stock.consume.q
billing.stock.result.q
billing.audit.q
```

DLQ:

```text
inventory.stock.consume.dlq
billing.stock.result.dlq
```

## 52.4 Garantia de entrega

Modelo assumido:

```text
at-least-once
```

Nunca prometer exatamente uma entrega.

Propriedade desejada:

```text
at-least-once transport
+
idempotent consumer
+
inbox
+
outbox
=
single business effect
```

## 52.5 Quorum queues

Para filas críticas:

```text
x-queue-type = quorum
```

Em desenvolvimento local com um nó isso demonstra configuração, mas não alta disponibilidade real.

HA real exige múltiplos nós RabbitMQ.

## 52.6 Publisher confirms

Outbox só marca evento como publicado após confirmação do broker.

## 52.7 Manual acknowledgements

Consumer:

```text
receive
BEGIN
dedupe inbox
business operation
outbox
COMMIT
ACK
```

Se o processo morrer antes do ACK:

```text
redelivery
```

Inbox impede efeito duplicado.

## 52.8 Retry

Falha transitória:

```text
retry
```

Falha permanente:

```text
não retry
```

Exemplos permanentes:

```text
OUT_OF_STOCK
INVALID_INVOICE
ALREADY_CLOSED
```

Exemplos transitórios:

```text
database timeout
temporary connection failure
downstream unavailable
```

## 52.9 Backoff

Estratégia inicial:

```text
5s
30s
2m
```

Depois:

```text
DLQ
```

Ajustar por teste, não por estética.

## 52.10 Transactional Outbox

Obrigatório para publicação de eventos críticos.

Nunca:

```text
COMMIT DB
publish Rabbit
```

sem mecanismo de recuperação.

## 52.11 Transactional Inbox

Obrigatório nos consumers que causam efeitos de negócio.

## 52.12 Saga

`close invoice` será Saga.

Não usar distributed transaction/2PC entre PostgreSQL e RabbitMQ.

## 52.13 Observabilidade de mensageria

Métricas:

```text
rabbit_publish_total
rabbit_publish_failed_total
consumer_processing_seconds
consumer_retry_total
dlq_messages_total
queue_depth
outbox_pending_total
outbox_oldest_age_seconds
```

Logs:

```text
event_id
correlation_id
causation_id
routing_key
attempt
```

Tracing:

```text
traceparent
```

propagado nos headers da mensagem.

---

# 53. Pacote máximo de diferenciais do desafio

Os opcionais do desafio serão tratados como objetivos reais.

## 53.1 Concorrência

Implementar:

```text
saldo 1
duas notas simultâneas
```

Resultado obrigatório:

```text
1 sucesso
1 OUT_OF_STOCK
saldo final = 0
```

## 53.2 Idempotência

Em HTTP:

```text
Idempotency-Key
```

Em eventos:

```text
event_id + inbox
```

Teste:

```text
100 requests iguais
```

Resultado:

```text
1 efeito de negócio
```

## 53.3 IA

IA será **auxiliar e não autoritativa**.

Feature recomendada:

```text
AI Operation Explainer
```

Entrada:

- timeline sanitizada;
- status;
- códigos de erro;
- tempos.

Saída:

- explicação amigável;
- resumo do processamento.

IA nunca decide:

- imposto;
- fechamento;
- saldo;
- autorização fiscal;
- regras de domínio.

## 53.4 Audit trail

Tabela/event stream de auditoria.

Exemplo:

```text
InvoiceCreated
ItemAdded
CloseRequested
StockConsumed
InvoiceClosed
DocumentGenerated
```

## 53.5 Stock ledger

Além de `products.balance`, manter movimentações.

Isso fornece rastreabilidade contábil/operacional.

## 53.6 SSE

Usar SSE para progresso da operação.

Evitar polling a cada segundo.

Fallback:

```text
polling com backoff
```

se conexão SSE cair repetidamente.

## 53.7 Health checks

```text
/health/live
/health/ready
```

Readiness considera dependências necessárias para a função do processo.

## 53.8 System Health UI

Tela:

```text
Billing
Inventory
RabbitMQ
Billing DB
Inventory DB
```

Não precisa expor internals sensíveis em produção.

## 53.9 Documento

Criar:

- print view;
- `@media print`;
- PDF quando fizer sentido.

Não fingir NF-e juridicamente autorizada se não houver integração oficial.

## 53.10 FiscalGateway

Preparar:

```go
type FiscalGateway interface {
    Authorize(ctx context.Context, doc FiscalDocument) (Authorization, error)
    Cancel(ctx context.Context, req CancelRequest) error
}
```

Implementação do desafio:

```text
LocalFiscalGateway
```

## 53.11 Observabilidade

OpenTelemetry:

- HTTP;
- PostgreSQL;
- RabbitMQ;
- use cases;
- Saga.

Grafana/Tempo:

- trace distribuído;
- KPIs;
- erro;
- latência;
- fila.

## 53.12 Performance

Provar com:

```text
k6
pprof
EXPLAIN ANALYZE
bundle analyzer
```

Nunca inventar capacidade.

---

# 54. Matriz de rastreabilidade e demonstração

| Requisito / diferencial | Implementação | Evidência no vídeo |
|---|---|---|
| Angular | Angular moderno + Signals/RxJS | telas + DevTools/código |
| Ciclo de vida | hooks somente onde realmente necessários | explicar componentes específicos |
| RxJS | HTTP, busca, SSE wrapper, retry/cancelamento | mostrar fluxo |
| UI library | Angular Aria/CDK + design system Korp próprio | componentes |
| Produto | Inventory Service | cadastrar/listar |
| Saldo | PostgreSQL + stock ledger | histórico |
| Nota sequencial | Billing + contador transacional | criar duas notas |
| Aberta/Fechada | Invoice aggregate | status |
| Múltiplos produtos | InvoiceItem | criação |
| Impressão | close workflow + print view | botão |
| Processing | operation + SSE | timeline |
| Baixa estoque | atomic update | antes/depois |
| 2 microsserviços | Billing + Inventory | diagrama/containers |
| Banco real | PostgreSQL por serviço | Docker / migration |
| Falha | RabbitMQ + Saga | derrubar Inventory |
| Recuperação | mensagem durável + consumer | religar Inventory |
| Concorrência | atomic conditional UPDATE | corrida |
| IA | Operation Explainer | erro explicado |
| Idempotência | key + inbox/outbox | requests repetidos |
| Erros backend | typed errors + problem response | cenário inválido |
| Dependências Go | Go Modules | go.mod/go.sum |
| Performance | k6/pprof | benchmark |
| Observabilidade | OTEL/Grafana/Tempo | trace |
| SDD | specs e ADRs | repositório |
| GitFlow | branches/tags/releases | Git history |

---

# 55. Regras para IA / coding agents

Este arquivo deve ser passado como contexto inicial para qualquer agente que implemente o projeto.

## 55.1 Antes de alterar código

O agente deve identificar:

1. qual spec está sendo implementada;
2. qual bounded context é dono da regra;
3. quais invariants podem ser afetados;
4. quais contratos são afetados;
5. quais testes precisam existir;
6. quais métricas/logs/traces precisam ser atualizados.

## 55.2 Proibições

Agente NÃO pode:

- compartilhar banco entre serviços;
- importar adapter dentro de domain;
- acessar tabela do outro bounded context;
- introduzir ORM/framework sem justificativa;
- adicionar Redis "para performance" sem benchmark;
- criar fila para CRUD simples;
- capturar erro e ignorar;
- adicionar retry infinito;
- gerar goroutine sem lifecycle;
- quebrar idempotência;
- modificar migration já publicada;
- alterar spec silenciosamente;
- remover acessibilidade para facilitar CSS;
- colocar Material/PrimeNG como base visual sem decisão explícita;
- mudar paleta Korp arbitrariamente;
- misturar regra fiscal com handler HTTP.

## 55.3 Ao implementar backend

Sempre preferir:

```text
domain
application
ports
adapters
```

Antes de:

```text
handler gigante
```

## 55.4 Ao implementar frontend

Sempre considerar:

```text
loading
empty
success
error
retry
mobile
keyboard
reduced motion
```

Não implementar apenas happy path desktop.

## 55.5 Ao alterar eventos

Precisa:

- versionar;
- atualizar AsyncAPI;
- manter compatibilidade quando possível;
- adicionar consumer test;
- registrar impacto em ADR/spec se relevante.

## 55.6 Ao alterar API

Precisa:

- atualizar OpenAPI;
- validar error responses;
- considerar idempotência;
- atualizar integração Angular.

## 55.7 Ao otimizar

Antes:

```text
baseline
```

Depois:

```text
benchmark
```

PR de performance deve mostrar:

```text
antes
depois
cenário
hardware/ambiente
```

---

# 56. Checklist de início da implementação

Antes da primeira feature:

## Repositório

- [ ] `main`
- [ ] `develop`
- [ ] branch protection
- [ ] PR template
- [ ] issue templates
- [ ] Conventional Commits
- [ ] CI inicial
- [ ] `.editorconfig`
- [ ] `.gitignore`
- [ ] `CODEOWNERS` opcional

## SDD

- [ ] `specs/product/vision.md`
- [ ] `specs/product/glossary.md`
- [ ] `specs/product/business-rules.md`
- [ ] `specs/architecture/system-context.md`
- [ ] `specs/architecture/runtime-flows.md`
- [ ] `specs/architecture/failure-modes.md`
- [ ] ADRs iniciais
- [ ] OpenAPI base
- [ ] AsyncAPI base

## Infra

- [ ] Docker Compose
- [ ] billing-db
- [ ] inventory-db
- [ ] RabbitMQ
- [ ] Caddy
- [ ] OTEL Collector
- [ ] Prometheus
- [ ] Grafana
- [ ] Tempo

## Backend

- [ ] `go.work`
- [ ] Billing skeleton
- [ ] Inventory skeleton
- [ ] config validation
- [ ] graceful shutdown
- [ ] health endpoints
- [ ] logging
- [ ] telemetry

## Frontend

- [ ] Angular app
- [ ] Montserrat self-host
- [ ] Korp tokens
- [ ] app shell
- [ ] responsive primitives
- [ ] Angular Aria/CDK
- [ ] HTTP layer
- [ ] error handling
- [ ] route lazy loading

## Primeiras specs

Ordem recomendada:

```text
SPEC-INV-001 Create Product
SPEC-INV-002 Consume Stock
SPEC-BIL-001 Create Invoice
SPEC-BIL-002 Close Invoice
SPEC-OPS-001 Recover Inventory Failure
SPEC-WEB-001 Product UI
SPEC-WEB-002 Invoice UI
SPEC-WEB-003 Close Progress UI
```

## Primeiro milestone

Considerar `v0.1.0` concluído quando:

```text
Inventory domain
+
Billing domain
+
PostgreSQL real
+
tests de domínio
+
specs aprovadas
```

Ainda sem RabbitMQ.

## Segundo milestone

`v0.2.0`:

```text
RabbitMQ
+
Outbox
+
Inbox
+
Saga
+
failure recovery
```

## Terceiro milestone

`v0.3.0`:

```text
Angular funcional
+
Design System Korp
+
responsive
+
SSE
```

## Quarto milestone

`v0.4.0`:

```text
observability
+
concurrency/idempotency demo
+
E2E
+
load test
+
performance report
```

## Release de entrega

```text
v1.0.0
```

Deve possuir:

- aplicação completa;
- README;
- arquitetura;
- specs;
- ADRs;
- OpenAPI;
- AsyncAPI;
- instruções Docker;
- testes;
- vídeo;
- benchmark;
- screenshots;
- lista explícita de requisitos atendidos.

---

# 57. Contexto curto para colar em uma IA coding agent

```text
Você está implementando o NFZIN, desafio técnico Korp.

Antes de escrever código, leia este arquivo inteiro e a spec da feature.

Stack:
- Angular moderno, Signals, RxJS, Angular Aria/CDK
- Design System Korp próprio
- Go + Clean Architecture
- PostgreSQL database-per-service
- Billing Service
- Inventory Service
- RabbitMQ somente em workflows assíncronos críticos
- Saga + Transactional Outbox + Inbox
- Idempotência + concorrência
- OpenAPI + AsyncAPI
- OpenTelemetry
- Docker Compose
- GitFlow
- Spec-Driven Development

Regras:
- domínio não conhece framework/adapters
- serviço não acessa banco do outro serviço
- CRUD simples continua REST
- fechamento da nota é Saga
- estoque não pode ficar negativo
- mensagem duplicada não pode duplicar efeito
- retries precisam ser limitados
- todo estado crítico precisa de erro/loading/success na UI
- layout precisa funcionar desktop/tablet/mobile
- manter identidade visual Korp
- não adicionar dependência sem justificar
- nenhuma otimização sem benchmark
- nenhuma feature relevante sem spec aprovada
- toda alteração deve possuir testes proporcionais ao risco
```

---

# 58. Resultado esperado

Ao final, o projeto deve ser capaz de demonstrar simultaneamente:

```text
produto bem desenhado
+
domínio correto
+
arquitetura distribuída coerente
+
resiliência
+
consistência
+
concorrência
+
idempotência
+
mensageria
+
observabilidade
+
performance comprovada
+
processo de engenharia disciplinado
```

A mensagem que o projeto precisa passar não é:

```text
"eu conheço muitas tecnologias"
```

É:

```text
"eu sei quando usar cada tecnologia, consigo justificar a decisão,
consigo provar a correção e consigo operar o sistema quando algo falha."
```

