# Estratégia de testes

## Pirâmide

```mermaid
flowchart BT
    Unit[Unitários: entidades e casos de uso]
    Integration[Integração: PostgreSQL e HTTP]
    E2E[E2E: jornadas críticas]
    Unit --> Integration --> E2E
```

## Unitários

- invariantes de `Product` e `Invoice`;
- transições de estado;
- quantidades e validações;
- comportamento dos casos de uso com ports controlados.

## Integração

- migrations em banco vazio;
- constraints e concorrência no PostgreSQL;
- handlers e contrato HTTP;
- UUIDs inválidos rejeitados antes da persistência;
- paginação padrão, limites e overflow de offset em produtos, notas e movimentos;
- limite de corpo, campos desconhecidos e documentos JSON excedentes;
- reserva, falha, retentativa e conclusão do fechamento;
- concorrência e idempotência do consumo de estoque.

## E2E

1. cadastrar produto;
2. criar nota;
3. adicionar produtos;
4. simular indisponibilidade e conferir o feedback recuperável;
5. repetir o fechamento após a recuperação;
6. acompanhar o indicador de processamento;
7. abrir o documento para impressão;
8. confirmar a baixa de estoque.

A CI executa essa recuperação contra a stack real: o Playwright interrompe o container do Inventory, verifica o feedback e o estado `OPEN`, restaura o serviço e repete o fechamento. Outro cenário usa falta de saldo em uma nota com dois itens para provar o rollback integral pela interface.

### Acessibilidade automatizada

A [suíte Axe + Playwright](../../apps/web/e2e/accessibility.spec.ts) verifica WCAG 2.0, 2.1 e 2.2 nos níveis A/AA. Ela cobre oito rotas principais e, com dados criados pelas APIs reais, os detalhes do produto, a nota fechada e o documento impresso. A execução local de referência concluiu `9/9` testes.

O arquivo pertence ao mesmo diretório executado por `npm run test:e2e`, portanto integra a jornada Playwright configurada na CI. A varredura automática detecta uma classe relevante de problemas, mas não substitui revisão manual por teclado, zoom e tecnologia assistiva.

## Controles operacionais

| Controle | Evidência | Uso |
| --- | --- | --- |
| Correlação e logs | testes de [Billing](../../services/billing/internal/adapters/http/observability_test.go) e [Inventory](../../services/inventory/internal/adapters/http/observability_test.go) | valida geração/preservação de `X-Request-ID`, rota normalizada, status e duração |
| Métricas | os mesmos testes dos middlewares | valida formato Prometheus e impede IDs dinâmicos nas labels |
| Headers HTTP | [script PowerShell](../../infra/caddy/security-headers.test.ps1) e [runbook](../runbooks/http-edge-security.md) | compara CSP e headers exatos em resposta estática e proxied |
| Bundle | budgets no [Angular](../../apps/web/angular.json) | `npm run build` alerta em `350 kB` e falha acima de `400 kB` no bundle inicial |
| Smoke HTTP | [runner e baseline](performance-budget.md) | falha em rede, timeout ou HTTP sem sucesso; tempos e throughput são informativos |
| Análise estática | [workflow CodeQL](../../.github/workflows/codeql.yml) | configura análise de Go e JavaScript/TypeScript; não comprova execução remota |
| Atualizações | [Dependabot](../../.github/dependabot.yml) | agenda propostas semanais para npm, Go Modules, Docker e GitHub Actions |

O [teste de headers](../../infra/caddy/security-headers.test.ps1) e o smoke HTTP são executados localmente sob demanda. CodeQL e Dependabot estão versionados para operar no repositório publicado; o estado remoto deve ser verificado no GitHub, sem inferência a partir da configuração local.

## Cenários críticos

- duas notas disputam o último item: um sucesso, uma rejeição e saldo zero;
- comando repetido: um único efeito de negócio;
- Inventory indisponível: nota permanece aberta e conclui após retentativa;
- resposta perdida depois da baixa: repetição não duplica o movimento.
- request ID recebido ou gerado: o mesmo identificador aparece na resposta, nos logs e na chamada Billing → Inventory;
- cardinalidade de métricas: caminhos com IDs diferentes são agregados pelo mesmo padrão de rota;
- entrada malformada: UUID, paginação ou JSON inválido produz erro controlado, sem atingir o banco desnecessariamente.
