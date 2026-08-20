# Conferência linha a linha contra o PDF do desafio

- Fonte normativa: `teste_prático_c_ou_go_+_angular.pdf` — "Projeto técnico: Sistema de emissão de Notas Fiscais", KORP ERP / VIASOFT.
- Conferido em: 2026-08-19, revisado em 2026-08-20
- **Prazo de entrega: 2026-08-24** (recebimento em 2026-08-17 + 7 dias corridos)
- Regra: **o PDF é a autoridade final.** Onde este repositório for além do PDF, é diferencial. Onde ficar aquém, é defeito — independentemente de quão bom seja o resto.

Legenda: **OK** — atendido com evidência executável · **PARCIAL** — atendido, com lacuna nomeada · **PENDENTE** — não atendido

---

## 1. Objetivo e formato de apresentação

| # | Exigência do PDF | Status | Evidência / lacuna |
|---|---|:-:|---|
| 1.1 | Aplicação **em Angular** | OK | [apps/web](../../apps/web) — Angular standalone, signals, control flow nativo |
| 1.2 | Apresentar resultados **em formato de vídeo** | **PENDENTE** | Roteiro pronto em [demo-script.md](../presentation/demo-script.md); a gravação não existe. É entregável obrigatório, não opcional |
| 1.3 | Vídeo demonstrando **as telas desenvolvidas** | PENDENTE | Depende de 1.2 |
| 1.4 | Vídeo demonstrando **as funcionalidades implementadas** | PENDENTE | Depende de 1.2 |
| 1.5 | Vídeo com **detalhamento técnico da solução** | PENDENTE | Conteúdo escrito pronto em [technical-details.md](../presentation/technical-details.md); falta narrar |

> **Risco número um da entrega.** O item 1.2 é a única exigência do PDF que nenhuma quantidade de código cobre. Um repositório impecável sem vídeo é uma entrega incompleta segundo o próprio enunciado.

---

## 2. Itens obrigatórios do detalhamento técnico

O PDF lista oito perguntas que o detalhamento **deve** responder. Todas estão respondidas em [technical-details.md](../presentation/technical-details.md).

| # | Pergunta do PDF | Status | Onde |
|---|---|:-:|---|
| 2.1 | Quais **ciclos de vida do Angular** foram utilizados | OK | Seção 1 |
| 2.2 | Se foi usado **RxJS** e como | OK | Seção 2 |
| 2.3 | Quais **outras bibliotecas** e para qual finalidade | OK | Seção 3 |
| 2.4 | Para **componentes visuais**, quais bibliotecas | OK | Seção 4 — a resposta é "nenhuma, componentes próprios sobre o Design System Korp". Precisa ser dita explicitamente no vídeo, ou soa como omissão |
| 2.5 | **Gerenciamento de dependências no Golang** | OK | Seção 5 — Go Modules, um `go.mod` por serviço, `go.work` para o desenvolvimento |
| 2.6 | Quais **frameworks** em Golang ou C# | OK | Seção 6 — biblioteca padrão (`net/http` com roteamento por padrão de rota do Go 1.22+), `pgx` para Postgres. A ausência deliberada de framework é uma decisão a defender, não a esconder |
| 2.7 | Como foram tratados **erros e exceções no backend** | OK | Seção 7 |
| 2.8 | Se usou **C#**, indicar **LINQ** e de que forma | OK | Seção 8 — não aplicável, trilha Go. Registrado explicitamente |

---

## 3. Escopo funcional

### 3.1 Cadastro de Produtos

| Campo / resultado exigido | Status | Evidência |
|---|:-:|---|
| Campo **Código** | OK | [SPEC-INV-001](../../specs/features/inventory/SPEC-INV-001-create-product.md), `services/inventory/internal/domain/product.go` |
| Campo **Descrição** (nome do produto) | OK | idem |
| Campo **Saldo** (quantidade disponível) | OK | idem |
| Produto previamente cadastrado, utilizável depois em notas | OK | [create_product_test.go](../../services/inventory/internal/application/create_product_test.go) e jornada E2E |

### 3.2 Cadastro de Notas Fiscais

| Campo / resultado exigido | Status | Evidência |
|---|:-:|---|
| **Numeração sequencial** | OK | Número gerado em transação — [SPEC-BIL-001](../../specs/features/billing/SPEC-BIL-001-create-invoice.md), [invoice_repository_integration_test.go](../../services/billing/internal/adapters/postgres/invoice_repository_integration_test.go) |
| **Status: Aberta ou Fechada** | OK | `InvoiceStatusOpen` / `InvoiceStatusClosed` em [invoice.go](../../services/billing/internal/domain/invoice.go) |
| **Múltiplos produtos com respectivas quantidades** | OK | [SPEC-BIL-002](../../specs/features/billing/SPEC-BIL-002-add-invoice-item.md) |
| Nota criada com status inicial **Aberta** | OK | [SPEC-BIL-001](../../specs/features/billing/SPEC-BIL-001-create-invoice.md) |

### 3.3 Impressão de Notas Fiscais

| Exigência | Status | Evidência |
|---|:-:|---|
| Botão de impressão **visível e intuitivo em tela** | OK | [invoice-detail-page.ts](../../apps/web/src/app/features/invoices/pages/invoice-detail-page/invoice-detail-page.ts) |
| Ao clicar, **exibir indicador de processamento** | OK | `processingStatus` com `IDLE` / `PROCESSING` / `FAILED` / `COMPLETED`; teste de componente em `invoice-detail-page.spec.ts` |
| Após finalização, **atualizar o status para Fechada** | OK | [SPEC-BIL-003](../../specs/features/billing/SPEC-BIL-003-close-invoice.md), [close_invoice_test.go](../../services/billing/internal/application/close_invoice_test.go) |
| **Não permitir impressão de notas com status diferente de Aberta** | OK | `ErrInvoiceNotOpen` guarda a transição no domínio — [invoice.go:95,121,142,158](../../services/billing/internal/domain/invoice.go) |
| **Atualizar o saldo dos produtos** conforme a quantidade usada | OK | [SPEC-INV-002](../../specs/features/inventory/SPEC-INV-002-consume-stock.md); exemplo do PDF (10 − 2 = 8) coberto por [consume_stock_test.go](../../services/inventory/internal/application/consume_stock_test.go) |

> **Verificação sugerida antes de gravar:** reproduzir o exemplo literal do PDF na tela — produto com saldo 10, nota com 2 unidades, saldo final 8 — e mostrá-lo no vídeo. É o único número que o enunciado escreve por extenso; vê-lo acontecer fecha a discussão.

---

## 4. Requisitos obrigatórios

| # | Requisito | Status | Evidência |
|---|---|:-:|---|
| 4.1 | **Arquitetura de microsserviços**, no mínimo dois | OK | `services/inventory` e `services/billing` — **módulos Go independentes**, bancos separados, nenhum acesso cruzado. [ADR-001](../adr/ADR-001-service-boundaries.md) |
| 4.1a | Serviço de **Estoque** — controle de produtos e saldos | OK | `services/inventory` |
| 4.1b | Serviço de **Faturamento** — gestão de notas fiscais | OK | `services/billing` |
| 4.2 | **Tratamento de falhas**: cenário em que um microsserviço falha | OK | Indisponibilidade do Inventory durante o fechamento — [ADR-005](../adr/ADR-005-mvp-closing-orchestration.md) |
| 4.2a | O sistema deve **se recuperar** da falha | OK | Nota permanece `OPEN`, retentativa reutiliza a chave `invoice-close:{invoiceId}` sem duplicar baixa |
| 4.2b | Deve **fornecer feedback apropriado ao usuário** sobre o erro | OK | `processingStatus = FAILED` com mensagem e ação de retentativa; [service-outage.spec.ts](../../apps/web/e2e/service-outage.spec.ts) |
| 4.3 | **Conexão real com banco de dados**, persistência física | OK | PostgreSQL por serviço, migrations versionadas, testes de integração contra banco real |

---

## 5. Requisitos opcionais

| # | Requisito | Status | Situação |
|---|---|:-:|---|
| 5.a | **Tratamento de concorrência** — produto com saldo 1 usado por duas notas ao mesmo tempo | OK | Atualização condicional dentro de transação; teste concorrente reproduzível em [stock_repository_integration_test.go](../../services/inventory/internal/adapters/postgres/stock_repository_integration_test.go). Cenário idêntico ao do PDF |
| 5.b | **Uso de Inteligência Artificial** | **PENDENTE** | [SPEC-AUT-001](../../specs/features/automation/SPEC-AUT-001-operation-explainer.md) e [ADR-004](../adr/ADR-004-ai-and-mcp-boundaries.md) estão aprovados; `contracts/openapi/automation.yaml` existe; **não há `services/automation`**. Especificado e não construído |
| 5.c | **Idempotência** | OK | Chave determinística + hash do comando + replay do resultado anterior; [SPEC-INV-002](../../specs/features/inventory/SPEC-INV-002-consume-stock.md) |

**Dois dos três opcionais estão fechados.** O terceiro é o item de maior retorno do plano — ver [hardening-plan.md](hardening-plan.md), item P1.

---

## 6. Orientações para entrega

| # | Exigência | Status | Situação |
|---|---|:-:|---|
| 6.1 | Repositório **público** no GitHub | PARCIAL | Existe em `github.com/robertfabio/DesafioKorp2026.2`. **Confirmar visibilidade pública antes do envio** |
| 6.2 | Repositório com o nome **`Korp_Teste_SeuNome`** | **PENDENTE** | O nome atual é `DesafioKorp2026.2`. O PDF especifica o padrão de nome literalmente. Renomear para **`Korp_Teste_FabioRoberto`** |
| 6.3 | Envio **por e-mail** para `rh@korp.com.br` | PENDENTE | Não enviado |
| 6.4 | Prazo de **7 dias corridos** após o recebimento do desafio | OK | Recebido em **2026-08-17**; prazo final **2026-08-24**. A data passa a constar no topo deste documento e governa o sequenciamento do [plano de fortalecimento](hardening-plan.md) |
| 6.5 | Envio contendo **link público do repositório** | PENDENTE | Depende de 6.1 e 6.2 |
| 6.6 | Envio contendo **link do vídeo** em nuvem | PENDENTE | Depende de 1.2 |
| 6.7 | Envio contendo **detalhamento técnico** conforme o documento | OK (conteúdo) | [technical-details.md](../presentation/technical-details.md) cobre os 8 itens; falta anexar ou linkar no e-mail |

> **Item 6.2 é o risco mais barato e mais grave do projeto.** Custa um clique e pode ser lido como não conformidade com a instrução mais explícita do enunciado. Renomear no GitHub preserva redirecionamento do `git remote`, mas o remote local deve ser atualizado mesmo assim.

---

## 7. Congruência entre repositório e PDF — divergências encontradas

Além dos pendentes acima, a conferência encontrou três incongruências internas:

| # | Divergência | Efeito | Ação |
|---|---|---|---|
| 7.1 | `contracts/openapi/automation.yaml` e duas specs de automação descrevem um serviço que **não existe** em `services/` | Um avaliador que abra o contrato encontra promessa sem implementação — o oposto da regra que sustenta este repositório, de que toda afirmação tenha lastro | Implementar (P1) ou marcar o contrato como `x-status: planned` de forma inequívoca |
| 7.2 | `NFZIN_CONTEXT_INITIAL_COMPLETE.md` (87 KB, 4.500+ linhas) planeja RabbitMQ, outbox, saga, SSE, OpenTelemetry, Rive, MCP e integração fiscal real — **nada disso está implementado** | O documento de contexto descreve um sistema diferente do que o repositório entrega. Se for lido pelo avaliador, cria expectativa que o código não cumpre | Marcá-lo explicitamente como **backlog de visão, não estado atual**, ou movê-lo para fora da raiz |
| 7.3 | O README afirma execução de referência `9/9` para acessibilidade e uma baseline de performance | São verdadeiras, mas **locais e não reproduzidas em CI** | Manter o texto atual, que já qualifica isso corretamente. Não promover a SLA |

O item 7.2 merece destaque: **a raiz do repositório é a primeira coisa que o avaliador vê.** Um arquivo de 87 KB descrevendo arquitetura não construída, ao lado de um README honesto, transmite ambiguidade sobre o que foi realmente entregue.

---

## 8. Placar

| Categoria | Total | OK | Parcial | Pendente |
|---|---:|---:|---:|---:|
| Apresentação em vídeo | 5 | 1 | 0 | 4 |
| Detalhamento técnico (8 perguntas) | 8 | 8 | 0 | 0 |
| Escopo funcional | 12 | 12 | 0 | 0 |
| Requisitos obrigatórios | 7 | 7 | 0 | 0 |
| Requisitos opcionais | 3 | 2 | 0 | 1 |
| Orientações de entrega | 7 | 2 | 1 | 4 |

**Leitura.** O produto está pronto: 100% do escopo funcional e 100% dos requisitos obrigatórios, com evidência executável. O que falta é **entrega** (vídeo, nome do repositório, e-mail) e **um opcional** (IA). Nenhum desses é problema de arquitetura — são itens de execução final, e é neles que o plano precisa se concentrar agora.
