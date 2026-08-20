# NFZIN

Aplicação full-stack desenvolvida para o desafio técnico da Korp. O fluxo cobre cadastro de produtos, criação de notas com múltiplos itens, fechamento, baixa segura de estoque e geração de um documento para impressão.

> **Escopo fiscal:** o NFZIN é uma demonstração técnica. Ele não autoriza NF-e ou NFS-e, não se comunica com a SEFAZ e não executa cálculo tributário real. O documento local é identificado como **SEM VALOR FISCAL**. Consulte o [escopo fiscal](docs/product/fiscal-scope.md).

## Executar

Pré-requisito: Docker Engine ou Docker Desktop com Docker Compose v2.

```bash
docker compose up --build --wait
```

Acesse [http://localhost:8080](http://localhost:8080). O Compose cria os dois bancos, aplica as migrations e aguarda os health checks antes de liberar a aplicação.

## Visão da solução

![Dashboard operacional do NFZIN](docs/presentation/screenshots/dashboard.png)

| Rastreabilidade do estoque | Documento demonstrativo |
| --- | --- |
| ![Timeline com saldo inicial e baixa por nota](docs/presentation/screenshots/stock-ledger.png) | ![Documento fechado identificado como sem valor fiscal](docs/presentation/screenshots/print-document.png) |

## Cobertura do desafio

| Tipo | Requisito | Implementação | Evidência |
| --- | --- | --- | --- |
| Obrigatório | Cadastrar produto com código, descrição e saldo | Inventory valida o domínio, persiste o produto e registra o saldo inicial | [SPEC-INV-001](specs/features/inventory/SPEC-INV-001-create-product.md) e [testes do caso de uso](services/inventory/internal/application/create_product_test.go) |
| Obrigatório | Criar nota sequencial, aberta e com múltiplos produtos | Billing gera o número em transação, mantém snapshots dos produtos e aceita vários itens com quantidade | [SPEC-BIL-001](specs/features/billing/SPEC-BIL-001-create-invoice.md), [SPEC-BIL-002](specs/features/billing/SPEC-BIL-002-add-invoice-item.md) e [integração PostgreSQL](services/billing/internal/adapters/postgres/invoice_repository_integration_test.go) |
| Obrigatório | Processar impressão, fechar a nota e atualizar o estoque | A ação parte de `OPEN`, exibe processamento, baixa o estoque e só libera o documento após `CLOSED` | [SPEC-BIL-003](specs/features/billing/SPEC-BIL-003-close-invoice.md), [teste de componente](apps/web/src/app/features/invoices/pages/invoice-detail-page/invoice-detail-page.spec.ts) e [jornada E2E](apps/web/e2e/critical-invoice-flow.spec.ts) |
| Obrigatório | Usar ao menos dois microsserviços | Billing e Inventory são serviços Go independentes; nenhum acessa o banco do outro | [ADR-001](docs/adr/ADR-001-service-boundaries.md) e [Compose](compose.yaml) |
| Obrigatório | Tratar falha de um serviço com recuperação e feedback | Indisponibilidade do Inventory mantém a nota aberta, registra falha e oferece retentativa segura | [ADR-005](docs/adr/ADR-005-mvp-closing-orchestration.md), [testes de fechamento](services/billing/internal/application/close_invoice_test.go) e [roteiro de falha](docs/presentation/demo-script.md) |
| Obrigatório | Persistir em banco real | Cada serviço possui PostgreSQL, migrations e testes de integração contra dependências reais | [migrations do Billing](services/billing/migrations/00001_create_billing.sql), [migrations do Inventory](services/inventory/migrations/00001_create_inventory.sql) e [estratégia de testes](docs/quality/test-strategy.md) |
| Opcional | Concorrência | O consumo usa atualização condicional dentro de transação; duas notas não consomem a última unidade | [teste concorrente reproduzível](services/inventory/internal/adapters/postgres/stock_repository_integration_test.go) |
| Opcional | Idempotência | Chave determinística, hash do comando e replay do resultado evitam baixa duplicada | [SPEC-INV-002](specs/features/inventory/SPEC-INV-002-consume-stock.md) e [testes de idempotência](services/inventory/internal/adapters/postgres/stock_repository_integration_test.go) |
| Opcional | Inteligência artificial | Não está habilitada no MVP executável; a evolução está especificada sem delegar decisões de estoque ou fiscais à IA | [SPEC-AUT-001](specs/features/automation/SPEC-AUT-001-operation-explainer.md) e [ADR-004](docs/adr/ADR-004-ai-and-mcp-boundaries.md) |

## Arquitetura

```mermaid
flowchart LR
    Operator[Operador] --> Web[Angular]
    Web --> Edge[Caddy / mesma origem]
    Edge --> Billing[Billing API / Go]
    Edge --> Inventory[Inventory API / Go]
    Billing -->|HTTP idempotente| Inventory
    Billing --> BillingDB[(Billing PostgreSQL)]
    Inventory --> InventoryDB[(Inventory PostgreSQL)]
```

O frontend acessa os serviços pela mesma origem. O Billing coordena o fechamento, mas a atomicidade do saldo pertence ao Inventory. Cada serviço mantém seu próprio banco e organiza domínio, casos de uso e adapters segundo a regra de dependência descrita na [arquitetura](docs/architecture/README.md).

## Diferenciais técnicos

- **Resposta perdida:** uma retentativa reutiliza `invoice-close:{invoiceId}`; se o Inventory já confirmou a baixa, ele devolve o resultado anterior sem criar outro movimento.
- **Atomicidade com múltiplos itens:** falta de saldo em qualquer item causa rollback integral; não existe consumo parcial da nota.
- **Estado operacional explícito:** `processingStatus` distingue `IDLE`, `PROCESSING`, `FAILED` e `COMPLETED`, sem confundir o processamento técnico com `OPEN` e `CLOSED`.
- **Ledger de estoque:** saldo inicial e baixas por nota viram movimentos persistidos, paginados e visíveis na timeline do produto.
- **Entradas previsíveis:** UUIDs inválidos falham antes da persistência; listagens usam paginação limitada e protegida contra overflow; escritas aceitam um único JSON de até 1 MiB, sem campos desconhecidos.
- **Observabilidade enxuta:** `X-Request-ID` percorre Billing e Inventory; [logs JSON e métricas Prometheus](docs/architecture/README.md#observabilidade-http) usam padrões de rota com cardinalidade controlada.
- **Acessibilidade verificável:** a [suíte Axe + Playwright](apps/web/e2e/accessibility.spec.ts) cobre as rotas principais, detalhes e o documento impresso segundo WCAG A/AA; a execução local de referência concluiu `9/9` testes.
- **Segurança na borda:** o Caddy aplica CSP e headers defensivos à aplicação e às APIs; um [teste executável](infra/caddy/security-headers.test.ps1) confere os valores e a remoção de `Server`.
- **Performance com limite explícito:** o build Angular possui budgets de bundle; o [smoke HTTP e sua baseline](docs/quality/performance-budget.md) são informativos e reproduzíveis, sem serem apresentados como SLA.
- **Interface Korp:** componentes próprios usam os tokens, a geometria e os estados funcionais do [Design System Korp](docs/design-system/README.md), com layout responsivo, foco visível e suporte a movimento reduzido.
- **Engenharia verificável:** regras em specs, decisões em ADRs, APIs em OpenAPI e quality gates com race detector, PostgreSQL e Playwright na [CI](.github/workflows/ci.yml). [CodeQL](.github/workflows/codeql.yml) e [Dependabot](.github/dependabot.yml) estão configurados; a execução remota deve ser confirmada após a publicação.

## Testes

Testes unitários e de componentes em containers:

```bash
make test
```

Integração com os PostgreSQL da stack, em PowerShell:

```powershell
$env:INVENTORY_TEST_DATABASE_URL='postgres://inventory:inventory@localhost:5433/inventory?sslmode=disable'
$env:BILLING_TEST_DATABASE_URL='postgres://billing:billing@localhost:5434/billing?sslmode=disable'
go test ./services/inventory/...
go test ./services/billing/...
```

Jornada crítica no navegador, com a stack disponível em `http://localhost:8080`:

```bash
cd apps/web
npm ci
npx playwright install chromium
npm run test:e2e
```

Somente a prova automatizada de acessibilidade:

```bash
npm run test:e2e -- e2e/accessibility.spec.ts
```

Verificações locais complementares, com a stack saudável:

```powershell
.\infra\caddy\security-headers.test.ps1
Set-Location apps/web
npm run performance:smoke
```

O teste de headers é determinístico. Os tempos e o throughput do smoke são apenas uma baseline comparável no mesmo ambiente.

O procedimento completo, incluindo diagnóstico e recuperação de indisponibilidade, está no [runbook local](docs/runbooks/local-development.md).

## Documentação

- [Detalhamento técnico solicitado](docs/presentation/technical-details.md): Angular, RxJS, bibliotecas, Go Modules, frameworks, erros e LINQ.
- [Roteiro de apresentação](docs/presentation/demo-script.md): demonstração funcional em cinco minutos, falha recuperável e perguntas prováveis.
- Contratos OpenAPI: [Billing](contracts/openapi/billing.yaml), [Inventory](contracts/openapi/inventory.yaml) e [fronteira planejada de automação](contracts/openapi/automation.yaml).
- [Especificações aprovadas](specs): requisitos e critérios de aceite por bounded context.
- [ADRs](docs/adr/README.md): decisões arquiteturais e seus trade-offs.
- [Arquitetura](docs/architecture/README.md): limites, dependências e fluxos Mermaid.
- [Estratégia de testes](docs/quality/test-strategy.md): pirâmide, integrações e cenários críticos.
- [Segurança HTTP na borda](docs/runbooks/http-edge-security.md): CSP, headers, limitações locais de TLS e verificação.
- [Budget de performance](docs/quality/performance-budget.md): limites do bundle, runner e baseline HTTP informativa.
