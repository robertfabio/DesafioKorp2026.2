# Plano de fortalecimento até a entrega

- Elaborado em: 2026-08-19, revisado em 2026-08-20
- **Prazo de entrega: 2026-08-24** — fixado a partir do recebimento em 2026-08-17
- Entradas: [challenge-compliance.md](challenge-compliance.md) (conferência contra o PDF) e um benchmark dos repositórios públicos do mesmo desafio, mantido fora desta entrega
- Escopo: o que fazer, em que ordem, e — igualmente importante — **o que não fazer**

---

## 1. Onde estamos

Fato verificado, não estimativa:

- **Escopo funcional do PDF: 100%.** Produtos, notas sequenciais com múltiplos itens, impressão com indicador de processamento, bloqueio de reimpressão e baixa de saldo.
- **Requisitos obrigatórios: 100%.** Dois microsserviços com módulos Go independentes e bancos separados, cenário de falha com recuperação e feedback, PostgreSQL real com migrations.
- **Opcionais: 2 de 3.** Concorrência e idempotência fechadas; **IA ausente**.
- **Testes passando.** `go test ./...` verde nos dois módulos; build da raiz OK.
- **Diferenciais que ninguém no campo tem:** ADRs, specs SDD, OpenAPI, CSP com teste executável, acessibilidade automatizada, CodeQL, Dependabot.

O produto está pronto. **O risco agora é de execução final, não de arquitetura.** É exatamente onde projetos bons são perdidos.

---

## 2. Registro de riscos

Ordenado por exposição (probabilidade × impacto).

| # | Risco | Prob. | Impacto | Exposição | Mitigação |
|---|---|:-:|:-:|:-:|---|
| R1 | **Vídeo não gravado a tempo.** É entregável obrigatório do PDF; nenhuma linha de código o substitui | Média | **Fatal** | **Crítica** | Bloco de tempo dedicado, antes de qualquer feature nova. Roteiro já existe |
| R2 | **134 arquivos não commitados** (90 modificados, 44 novos, ~3.850 linhas) vivem só nesta máquina | Alta | **Fatal** | **Crítica** | Commitar e enviar hoje, em blocos coerentes. Sem push, um disco perdido apaga o projeto |
| R3 | **A CI nunca rodou.** `.github/` está *untracked* — os dois jobs existem apenas localmente | **Certa** | Alto | **Crítica** | Sai junto com R2. A primeira execução real vai encontrar coisas; é melhor encontrá-las agora |
| R4 | **Nome do repositório não segue `Korp_Teste_SeuNome`** | **Certa** | Alto | **Crítica** | Renomear para `Korp_Teste_FabioRoberto` e atualizar o remote local |
| R5 | ~~Prazo real desconhecido~~ — **resolvido em 2026-08-20**: recebimento 17/08, entrega até **24/08** | — | — | **Fechado** | Data fixada no topo deste documento e no item 6.4 de [challenge-compliance.md](challenge-compliance.md) |
| R6 | **IA implementada às pressas quebra a base sólida** | Média | Alto | Alta | Serviço separado, somente leitura, sem acesso a banco de domínio, atrás de flag. Ver seção 4 |
| R7 | **`docker compose up` falha na máquina do avaliador** | Média | Alto | Alta | Ensaio em clone limpo, em diretório novo, com `docker system prune` antes |
| R8 | **`NFZIN_CONTEXT_INITIAL_COMPLETE.md` (87 KB) descreve um sistema que não construímos** | Alta | Médio | Média | Marcar como backlog de visão ou tirar da raiz. Ver R11 |
| R9 | **Contrato `automation.yaml` sem serviço correspondente** | **Certa** | Médio | Média | Resolvido por P1 (implementar) ou por marcação explícita de status |
| R10 | **Perseguir a superfície da entrega mais completa do campo** (auth, RabbitMQ, bulk) e desestabilizar o que funciona | Média | Alto | Média | Lista de não-escopo na seção 6. Decisão já tomada |
| R11 | **Ruído na raiz do repositório.** Primeira impressão do avaliador é a listagem de arquivos | Alta | Médio | Média | `tmp/` fora do repositório; contexto de visão fora da raiz |
| R12 | **Rate limiting quebra os testes E2E** ao serem rodados em sequência | Média | Médio | Baixa | Limites generosos, configuráveis por variável de ambiente, desabilitáveis em teste |

**R1 a R4 são bloqueantes.** Nenhuma feature nova antes deles.

---

## 3. Prioridades

### P0 — Entrega (sem isto, o resto não importa)

| # | Ação | Critério de conclusão |
|---|---|---|
| P0.1 | ~~Localizar o e-mail original e fixar a data limite~~ — **concluído em 2026-08-20** | Prazo **2026-08-24** escrito no topo de [challenge-compliance.md](challenge-compliance.md); item 6.4 marcado OK |
| P0.2 | **Commitar o working tree** em blocos coerentes, seguindo [commit-plan.md](commit-plan.md), e fazer push | `git status` limpo; histórico legível; nenhum commit genérico |
| P0.3 | **Verificar a CI** na primeira execução real e corrigir o que quebrar | Ambos os jobs verdes no GitHub Actions |
| P0.4 | **Renomear o repositório** para `Korp_Teste_FabioRoberto`, atualizar `git remote`, confirmar visibilidade pública | Repositório acessível deslogado, no nome exigido |
| P0.5 | **Ensaio de clone limpo**: clonar em diretório novo, `docker compose up --build --wait`, percorrer o fluxo completo | Fluxo produto → nota → impressão → saldo funciona sem nenhum passo extra |
| P0.6 | **Gravar o vídeo** — telas, funcionalidades e as 8 respostas do detalhamento técnico | Vídeo publicado em nuvem, link acessível |
| P0.7 | **Enviar o e-mail** para `rh@korp.com.br` com repositório, vídeo e detalhamento | Enviado dentro do prazo de P0.1 |

### P1 — Fechar o único gap de escopo

| # | Ação | Critério de conclusão |
|---|---|---|
| P1.1 | Implementar **[SPEC-AUT-001](../../specs/features/automation/SPEC-AUT-001-operation-explainer.md)** conforme o desenho da seção 4 | Requisito opcional (b) do PDF atendido, com teste |
| P1.2 | Alinhar `contracts/openapi/automation.yaml` ao que foi construído | Contrato e implementação congruentes |
| P1.3 | Atualizar a linha "Inteligência artificial" na tabela de cobertura do README | Afirma implementação, com link para spec e teste |

### P2 — Diferenciação de baixo custo

| # | Ação | Critério de conclusão |
|---|---|---|
| P2.1 | **Prometheus + Grafana** no Compose, com dashboard provisionado sobre as métricas já emitidas | `docker compose --profile observability up` entrega dashboard pronto, sem clique de configuração |
| P2.2 | **Rate limiting** por rota nos dois serviços, configurável e com `Retry-After` | Teste cobrindo o `429`; E2E continua verde |
| P2.3 | Resolver R8 e R11 — ruído da raiz e documento de visão | Raiz do repositório contém apenas o que o avaliador precisa ver |

### P3 — Não fazer

Ver seção 6.

---

## 4. Desenho da IA (P1.1) — como não quebrar a base

O maior risco de P1 é introduzir instabilidade num sistema que já está correto. O desenho abaixo torna isso estruturalmente improvável.

### Princípios não negociáveis

1. **Serviço separado.** `services/automation`, módulo Go próprio, como Billing e Inventory. Nenhuma linha nova em Billing ou Inventory.
2. **Somente leitura, sem estado.** Sem banco de domínio, sem escrita, sem transição de status. O pior caso de um bug é uma explicação ruim — nunca um saldo errado ou uma nota fechada indevidamente.
3. **Fronteira já decidida.** [ADR-004](../adr/ADR-004-ai-and-mcp-boundaries.md) já define o que a IA pode e não pode fazer. Ele vale como está; o código o obedece.
4. **Entrada sanitizada.** Timeline técnica, códigos de erro públicos, durações. Nenhum secret, stack trace, credencial ou payload bruto.

### A decisão que nos separa do campo

A entrega mais forte do campo só demonstra IA se o avaliador provisionar uma conta de LLM em nuvem. Sem chave, a funcionalidade some da tela. **A nossa precisa funcionar em qualquer máquina, sem configuração.**

Dois caminhos, uma interface:

- **Caminho determinístico (padrão, sempre ativo).** A explicação é montada a partir da própria timeline por regras: qual etapa falhou, qual código de erro, o que o sistema já está fazendo a respeito, qual o próximo passo seguro. Sem rede, sem chave, sem latência variável. **É este caminho que aparece no vídeo.**
- **Caminho com LLM (opcional, sob flag).** Quando há provedor configurado, a mesma timeline sanitizada gera uma redação mais natural. Timeout curto e *fallback* para o caminho determinístico em qualquer erro — indisponibilidade, resposta malformada, estouro de tempo.

Isso dá três coisas de uma vez: o requisito opcional (b) atendido de forma verificável; uma demonstração que não depende de infraestrutura de terceiros; e um argumento técnico defensável na entrevista — *a IA melhora a explicação, não decide nada, e o sistema não depende dela para funcionar*.

### Por que "explicar a falha" é a escolha certa

As demais entregas do campo usaram IA para rascunho de nota, conferência, insights de venda e sugestão de reposição — todos usos periféricos ao enunciado. A nossa escolha reforça o **requisito obrigatório 4.2** (tratamento de falhas com feedback apropriado ao usuário): a IA traduz uma falha de microsserviço em linguagem que o operador entende e sabe o que fazer a respeito. É o único uso de IA no campo que fortalece um item obrigatório em vez de decorar um opcional.

### Critérios de aceite

Já estão escritos na [SPEC-AUT-001](../../specs/features/automation/SPEC-AUT-001-operation-explainer.md), em Gherkin. Não inventar novos — implementar contra os existentes.

---

## 5. Ordem de execução

O sequenciamento importa mais que a lista.

```
1. P0.1  fixar prazo                    ← define tudo o que vem depois
2. P0.2  commit + push                  ← elimina o risco de perda total
3. P0.3  CI verde                       ← descobre o que está quebrado, cedo
4. P0.4  renomear repositório
5. P0.5  ensaio de clone limpo          ← prova que o avaliador consegue rodar
   ─────────── ponto de decisão ───────────
6. P1    IA                             ← só se o prazo de P0.1 permitir
7. P2.1  Prometheus + Grafana
8. P2.2  rate limiting
9. P2.3  limpeza da raiz
   ─────────── congelamento ───────────
10. P0.6 gravar vídeo                   ← sobre o estado congelado
11. P0.7 enviar e-mail
```

**Ponto de decisão após o passo 5.** Com P0.1 respondido, decide-se quanto de P1 e P2 cabe. Se o prazo for curto, **P1 (IA) tem precedência absoluta sobre P2** — é requisito do PDF; P2 é ornamento estratégico.

**Regra de congelamento.** Nada entra no código depois do passo 9. O vídeo é gravado sobre um estado estável e verificado. Um sistema quebrando durante a gravação custa mais do que qualquer feature vale.

---

## 6. Não-escopo — decidido, não esquecido

Estas capacidades aparecem na entrega mais completa do campo e **não serão perseguidas**. Registrar a decisão é o que impede que ela seja reaberta sob pressão.

| Capacidade | Por que não |
|---|---|
| **RabbitMQ + outbox + DLQ** | O PDF não pede mensageria. [ADR-005](../adr/ADR-005-mvp-closing-orchestration.md) já justifica o fechamento HTTP síncrono idempotente, que atende ao requisito 4.2 com menos partes móveis. Trocar isso agora arrisca a correção que já está provada, para resolver um problema que não temos |
| **Autenticação / RBAC / JWT** | Não está no enunciado. E o campo mostra o custo: a única entrega que implementou a trilha inteira não conseguiu fechá-la — todo cadastro nasce administrador, por falta da tela de promoção de usuário |
| **Operações em lote, import de catálogo** | Superfície de produto sem requisito correspondente |
| **Paginação por cursor** | A paginação atual é limitada e correta. Trocar por cursor é otimização para um volume que este sistema não tem |
| **SSE / WebSocket** | O indicador de processamento exigido pelo PDF já funciona sem canal persistente |
| **OpenTelemetry / tracing distribuído** | Com dois serviços, `X-Request-ID` propagado resolve a correlação. Tracing completo é custo de infraestrutura sem ganho demonstrável nesta escala |
| **MCP, Rive, integração fiscal real** | Constam do documento de visão. Não são escopo desta entrega — e é justamente essa distinção que o R8 precisa deixar clara |

---

## 7. Definition of Done da entrega

Nenhum item marcado sem verificação real.

**Código**
- [ ] `git status` limpo, tudo enviado
- [ ] CI verde nos dois jobs, no GitHub
- [ ] `go test ./...` verde nos dois módulos
- [ ] Testes de integração com PostgreSQL verdes
- [ ] Playwright verde: jornada crítica, indisponibilidade e acessibilidade

**Execução**
- [ ] Clone limpo em diretório novo sobe com `docker compose up --build --wait`
- [ ] Fluxo completo funciona sem passo manual não documentado
- [ ] Exemplo literal do PDF reproduzido: saldo 10 − 2 unidades = 8

**Conformidade com o PDF**
- [ ] Repositório público, no nome `Korp_Teste_FabioRoberto`
- [ ] As 8 perguntas do detalhamento técnico respondidas por escrito **e** no vídeo
- [ ] Vídeo cobrindo telas, funcionalidades e detalhamento
- [ ] E-mail para `rh@korp.com.br` com os três itens exigidos, dentro do prazo

**Integridade**
- [ ] Toda afirmação do README aponta para spec, ADR ou teste executável
- [ ] Nenhum contrato descreve serviço inexistente
- [ ] Nenhum documento na raiz descreve arquitetura não construída como se estivesse pronta

---

## 8. O princípio que decide os casos duvidosos

Quando surgir a dúvida entre acrescentar mais uma capacidade ou consolidar o que existe, **consolidar vence**.

O campo já mostrou como se perde este desafio: README extenso sobre base não testada, camadas nomeadas mas vazias, escopo fiscal amplo dentro de um único arquivo de milhares de linhas. A maioria das entregas tem um único commit, sem histórico de trabalho. Várias não têm um único teste automatizado.

A nossa vantagem não é ter mais recursos — é que **cada coisa que afirmamos pode ser verificada por quem lê**. Essa propriedade se perde por acréscimo apressado, nunca por contenção.
