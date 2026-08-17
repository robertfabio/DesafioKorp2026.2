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
    ContainerQueue(broker, "Broker", "RabbitMQ", "Coordenação assíncrona")

    Rel(operator, web, "Usa")
    Rel(web, billing, "HTTP / SSE")
    Rel(web, inventory, "HTTP")
    Rel(billing, billingDb, "SQL")
    Rel(inventory, inventoryDb, "SQL")
    Rel(billing, broker, "Publica e consome")
    Rel(inventory, broker, "Publica e consome")
```

## Regra de dependência

```mermaid
flowchart BT
    Adapters[Adapters: HTTP, PostgreSQL, RabbitMQ] --> Application[Application: use cases]
    Application --> Domain[Domain: entities and invariants]
    Adapters -. implementam .-> Ports[Ports]
    Application --> Ports
```

O domínio não conhece detalhes de transporte, persistência, mensageria ou observabilidade.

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
    participant Broker as RabbitMQ
    participant Inventory

    Operator->>Web: Fechar e imprimir
    Web->>Billing: POST /invoices/{id}/close
    Billing-->>Web: 202 + operationId
    Billing->>Broker: invoice.close-requested.v1
    Broker->>Inventory: consume
    Inventory->>Inventory: baixa atômica
    Inventory->>Broker: stock-consumed.v1
    Broker->>Billing: consume
    Billing->>Billing: fecha nota
    Billing-->>Web: SSE invoice.closed
    Web-->>Operator: documento pronto
```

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
