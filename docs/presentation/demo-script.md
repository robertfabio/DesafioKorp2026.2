# Roteiro de apresentação

## Preparação

1. Execute `docker compose up --build --wait`.
2. Confirme os três health checks descritos no runbook.
3. Execute `.\infra\caddy\security-headers.test.ps1` na raiz.
4. Em `apps/web`, execute `npm run test:e2e -- e2e/accessibility.spec.ts` e registre o resultado local `9/9`.
5. Deixe abertas as páginas `Dashboard`, `Produtos`, `Notas fiscais` e `Saúde do sistema`.
6. Use códigos de produto curtos e legíveis, como `ACO-001` e `CABO-001`.

Evidências para abrir durante perguntas: [Axe E2E](../../apps/web/e2e/accessibility.spec.ts), [segurança da borda](../runbooks/http-edge-security.md), [budget e baseline](../quality/performance-budget.md), [arquitetura observável](../architecture/README.md#observabilidade-http) e [estratégia de testes](../quality/test-strategy.md).

## Vídeo de 5 minutos

### 1. Contexto e arquitetura — 40 segundos

- O NFZIN é um sistema simplificado para o desafio, não um emissor fiscal autorizado.
- Angular acessa Billing e Inventory pela mesma origem no Caddy.
- Billing e Inventory são microsserviços Go independentes e possuem bancos PostgreSQL próprios.
- O fechamento usa HTTP idempotente: o Billing só fecha a nota depois da baixa atômica no Inventory.

### 2. Jornada principal — 2 minutos

1. Cadastre `ACO-001`, descrição `Chapa de aço`, saldo `10`.
2. Crie uma nota aberta e destaque a numeração sequencial.
3. Adicione `2` unidades e abra a revisão.
4. Selecione `Fechar e imprimir` e mostre o indicador de processamento.
5. Confirme `FECHADA`, abra o documento e destaque `SEM VALOR FISCAL`.
6. Volte ao produto e confirme saldo `8`.

### 3. Falha e recuperação — 1 minuto

1. Prepare outra nota aberta.
2. Execute `docker compose stop inventory-api`.
3. Tente fechar e mostre o feedback: a nota continua aberta e a impressão não é liberada.
4. Execute `docker compose start inventory-api` e aguarde o health check.
5. Selecione `Tentar novamente` e confirme o fechamento.
6. Explique que a chave `invoice-close:{invoiceId}` impede baixa duplicada até quando uma resposta se perde.

### 4. Diferenciais técnicos — 1 minuto

- Concorrência: `UPDATE ... WHERE balance >= quantity` garante que duas notas não consumam a última unidade.
- Atomicidade: falta de saldo em um item desfaz o consumo completo.
- Idempotência: chave e hash do conteúdo identificam repetição segura ou conflito.
- Resiliência: estados `PROCESSING`, `FAILED` e `COMPLETED` deixam o resultado explícito e recuperável.
- Contratos HTTP: UUIDs são validados; listagens de produtos, notas e movimentos são paginadas; JSON de escrita possui limite e rejeita campos ou documentos excedentes.
- Acessibilidade: Axe + Playwright verifica WCAG A/AA nas rotas principais, detalhes e impressão; a execução local de referência concluiu `9/9`.
- Segurança: o Caddy aplica CSP e headers defensivos, conferidos por teste. CodeQL e Dependabot estão configurados, sem alegar resultado remoto antes da publicação.
- Operação: `X-Request-ID` correlaciona os serviços; logs JSON e métricas usam padrões de rota sem IDs em labels.
- Performance: o build possui budget de bundle; o smoke HTTP registra uma baseline local informativa, não um SLA.

### 5. Encerramento — 20 segundos

- O MVP entrega todos os requisitos obrigatórios e demonstra concorrência e idempotência.
- RabbitMQ, IA e MCP estão documentados como evolução, mas não são apresentados como prontos.
- Uma integração fiscal real ficaria atrás de um gateway e exigiria validação oficial vigente.

## Detalhamento técnico solicitado

### Angular

- Ciclo de vida: `OnInit` carrega dados iniciais nas páginas de dashboard, produtos, notas, saúde e operações.
- Estado: Signals mantêm estados de dados, carregamento, erro e processamento com `OnPush`.
- RxJS: `forkJoin` agrega leituras do dashboard; `finalize` encerra estados ocupados; `filter`, `map` e `toSignal` transformam eventos do Router; `HttpClient` expõe observables nas fronteiras de API.
- Dependências visuais: não há framework de componentes; o design system usa SCSS, CSS variables, Montserrat local e motion funcional com suporte a `prefers-reduced-motion`.
- Testes: Vitest/jsdom para unidades e Playwright para a jornada crítica no navegador.

### Go

- Dependências: Go Modules por serviço (`go.mod` e `go.sum`) e `go.work` no monorepo.
- Framework HTTP: biblioteca padrão `net/http`; não há framework web.
- Persistência: `pgx/v5` e PostgreSQL, com migrations executadas por Goose na imagem Docker.
- Erros: sentinelas de domínio/aplicação são mapeadas para HTTP e `application/problem+json`; detalhes internos não são expostos.
- Operação: timeouts HTTP, UUID e paginação validados, limites de corpo, JSON estrito, health checks, request ID, logs estruturados, métricas e graceful shutdown.

## Perguntas prováveis

**Por que não RabbitMQ?**

O desafio não exige broker. O ADR-005 prioriza um fluxo HTTP idempotente completo e demonstrável. Mensageria só deve entrar com outbox, inbox, redelivery e testes reais, não como componente decorativo.

**O documento é uma NF-e?**

Não. É um documento demonstrativo `SEM VALOR FISCAL`. Não existe autorização SEFAZ, assinatura, XML ou cálculo tributário real.

**Como o sistema recupera uma resposta perdida?**

O Billing repete o mesmo consumo. O Inventory compara a chave e o hash, retorna o sucesso anterior sem nova baixa e permite ao Billing concluir a nota.

**Como provar a concorrência?**

O teste de integração dispara dois consumos concorrentes, equivalentes a duas notas, contra saldo `1`; exige um sucesso, uma rejeição, saldo final `0` e um único movimento.

**Como a acessibilidade foi verificada?**

A suíte injeta Axe no Chromium via Playwright e verifica WCAG A/AA em oito rotas e nos estados reais de produto, nota fechada e impressão. O resultado `9/9` se refere à execução local de referência e não substitui testes manuais com teclado e tecnologia assistiva.

**CodeQL e Dependabot já estão verdes no GitHub?**

Eles estão configurados no repositório para Go, JavaScript/TypeScript e atualizações de npm, Go Modules, Docker e Actions. O status remoto só deve ser afirmado depois da publicação e da execução na plataforma.
