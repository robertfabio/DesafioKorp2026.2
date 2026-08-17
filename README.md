# NFZIN

Sistema de emissão simplificada de notas fiscais desenvolvido para o desafio técnico da Korp.

## Escopo

- cadastro e controle de estoque de produtos;
- criação de notas com numeração sequencial;
- inclusão de múltiplos produtos;
- fechamento e impressão de notas;
- baixa de estoque segura;
- recuperação de falhas entre os serviços.

## Arquitetura

O sistema é composto por uma aplicação Angular e dois serviços Go independentes:

- `inventory`: produtos, saldos e movimentações;
- `billing`: notas, itens e processo de fechamento.

Cada serviço possui seu próprio banco PostgreSQL. O fechamento da nota será coordenado de forma assíncrona por RabbitMQ.

```mermaid
flowchart LR
    Browser[Angular] -->|HTTP / SSE| Edge[Reverse proxy]
    Edge --> Billing[Billing service]
    Edge --> Inventory[Inventory service]
    Billing --> BillingDB[(Billing DB)]
    Inventory --> InventoryDB[(Inventory DB)]
    Billing <--> RabbitMQ[(RabbitMQ)]
    Inventory <--> RabbitMQ
```

Consulte [docs/architecture/README.md](docs/architecture/README.md) para as decisões e os fluxos detalhados.

O processo de evolução e Git Flow está em [docs/process/development-workflow.md](docs/process/development-workflow.md).

As interfaces seguem o [Design System Korp](docs/design-system/README.md), e os limites do documento brasileiro estão definidos em [Escopo fiscal](docs/product/fiscal-scope.md).

Para executar a stack completa, consulte o [runbook Docker](docs/runbooks/local-development.md).

## Desenvolvimento

O domínio segue DDD leve e Clean Architecture. Invariantes são desenvolvidas por TDD; integrações usam dependências reais em ambiente isolado; os fluxos críticos são validados por testes E2E.

Comandos serão adicionados ao `Makefile` conforme cada aplicação entrar no repositório.
