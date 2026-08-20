# Arquitetura

## Contexto

```mermaid
C4Context
    title Contexto do NFZIN
    Person(operator, "Operador", "Cadastra produtos, cria e imprime notas")
    System(nfzin, "NFZIN", "Controla notas e estoque")
    Rel(operator, nfzin, "Opera", "HTTPS")
```

## Contêineres

```mermaid
C4Container
    title Contêineres do NFZIN
    Person(operator, "Operador")
    Container(web, "Web", "Angular", "Interface operacional")
    Container(billing, "Billing", "Go", "Notas e fechamento")
    Container(inventory, "Inventory", "Go", "Produtos e estoque")
    ContainerDb(billingDb, "Billing DB", "PostgreSQL", "Dados de faturamento")
    ContainerDb(inventoryDb, "Inventory DB", "PostgreSQL", "Dados de estoque")

    Rel(operator, web, "Usa")
    Rel(web, billing, "HTTP")
    Rel(web, inventory, "HTTP")
    Rel(billing, inventory, "Consome estoque", "HTTP idempotente")
    Rel(billing, billingDb, "SQL")
    Rel(inventory, inventoryDb, "SQL")
```

## Regra de dependência

```mermaid
flowchart BT
    Adapters[Adapters: HTTP e PostgreSQL] --> Application[Application: use cases]
    Application --> Domain[Domain: entities and invariants]
    Adapters -. implementam .-> Ports[Ports]
    Application --> Ports
```

O domínio não conhece detalhes de transporte, persistência, mensageria ou observabilidade.

## Observabilidade HTTP

```mermaid
sequenceDiagram
    participant Client as Cliente
    participant Billing
    participant Inventory
    Client->>Billing: HTTP + X-Request-ID opcional
    Billing->>Billing: valida ou gera o request ID
    Billing->>Inventory: HTTP + mesmo X-Request-ID
    Inventory-->>Billing: resposta + X-Request-ID
    Billing-->>Client: resposta + X-Request-ID
    Billing->>Billing: log JSON e métricas por route pattern
    Inventory->>Inventory: log JSON e métricas por route pattern
```

Billing e Inventory expõem `GET /metrics` em suas portas operacionais. O middleware registra o identificador da requisição, método, padrão estático da rota, status e duração. As métricas no formato de exposição do Prometheus agregam contagem e soma da duração apenas por método normalizado, padrão de rota e status; IDs e caminhos dinâmicos nunca viram labels.

Os endpoints operacionais `/health/*` e `/metrics` ficam fora do contrato funcional `/api/v1`. Nenhum componente de observabilidade é importado pelo domínio.

## Fronteira entre frontend e backend

```mermaid
flowchart LR
    Web[apps/web<br/>Angular] -->|/api/inventory/*| Edge[infra/caddy]
    Web -->|/api/billing/*| Edge
    Edge -->|/api/v1/*| Inventory[services/inventory]
    Edge -->|/api/v1/*| Billing[services/billing]
    Inventory --> InventoryDB[(inventory-db)]
    Billing --> BillingDB[(billing-db)]
```

O navegador acessa apenas o Caddy pela mesma origem. Os prefixos externos identificam o serviço; o proxy traduz esses caminhos para o contrato interno `/api/v1`. O frontend não conhece nomes de containers, portas internas ou credenciais.

## Fechamento da nota

```mermaid
sequenceDiagram
    actor Operator as Operador
    participant Web as Angular
    participant Billing
    participant Inventory

    Operator->>Web: Fechar e imprimir
    Web->>Billing: POST /invoices/{id}/close
    Billing->>Billing: bloqueia itens e marca PROCESSING
    Billing->>Inventory: POST /stock-consumptions + Idempotency-Key
    Inventory->>Inventory: baixa atômica
    alt consumo confirmado
        Inventory-->>Billing: 204
        Billing->>Billing: marca CLOSED / COMPLETED
        Billing-->>Web: 200 + nota fechada
        Web-->>Operator: libera documento
    else Inventory indisponível ou rejeição
        Inventory-->>Billing: problem+json
        Billing->>Billing: mantém OPEN e marca FAILED
        Billing-->>Web: Problem Details com indicação explícita de retentativa
        Web-->>Operator: informa falha e oferece retentativa
    end
```

Se a baixa for confirmada e a resposta se perder antes de o Billing concluir, a retentativa reutiliza a mesma chave. O Inventory devolve o sucesso anterior sem criar outro movimento, e o Billing finaliza a nota. Consulte [ADR-005](../adr/ADR-005-mvp-closing-orchestration.md).

## Documentos relacionados

- [Decisões](../adr/README.md)
- [Estratégia de testes](../quality/test-strategy.md)
- [Regras de negócio](../../specs/product/business-rules.md)

## Consumo atômico de estoque

```mermaid
flowchart TD
    Start[Receber consumo] --> Key{Chave já existe?}
    Key -->|Mesmo conteúdo e concluída| Done[Retornar sucesso anterior]
    Key -->|Conteúdo diferente| Conflict[Rejeitar conflito]
    Key -->|Não| Order[Consolidar e ordenar produtos]
    Order --> Transaction[Iniciar transação]
    Transaction --> Update[Atualizar saldo com condição balance >= quantity]
    Update -->|Algum item sem saldo| Rollback[Rollback integral]
    Update -->|Todos atualizados| Movements[Registrar movimentos]
    Movements --> Commit[Confirmar transação]
```
