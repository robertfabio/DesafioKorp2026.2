# Execução local com Docker

## Pré-requisitos

- Docker Engine ou Docker Desktop;
- Docker Compose v2;
- portas `8080`, `8081`, `8082`, `5433` e `5434` disponíveis.

Node, Go e PostgreSQL não precisam estar instalados na máquina para executar ou testar o projeto.

## Validar configuração

```bash
docker compose config --quiet
```

## Executar testes

```bash
docker build --target test -f services/inventory/Dockerfile .
docker build --target test -f services/billing/Dockerfile .
docker build --target test -f apps/web/Dockerfile .
```

## Subir o MVP

```bash
docker compose up --build --wait
```

```mermaid
flowchart LR
    InventoryDB[inventory-db saudável] --> InventoryMigration[inventory-migrate]
    InventoryMigration --> InventoryAPI[inventory-api saudável]
    BillingDB[billing-db saudável] --> BillingMigration[billing-migrate]
    BillingMigration --> BillingAPI[billing-api saudável]
    InventoryAPI --> BillingAPI
    InventoryAPI --> Web[web / Caddy]
    BillingAPI --> Web
```

Acesse [http://localhost:8080](http://localhost:8080).

## Fluxo manual do checkpoint

1. Abrir `Produtos`.
2. Cadastrar um produto com saldo positivo.
3. Confirmar que o produto aparece na tabela.
4. Abrir `Notas fiscais`.
5. Criar uma nota.
6. Selecionar o produto cadastrado e informar a quantidade.
7. Confirmar que o item aparece na nota.

## Diagnóstico

```bash
docker compose ps
docker compose logs --tail=200 inventory-api
docker compose logs --tail=200 billing-api
docker compose logs --tail=200 web
```

Health checks:

```text
http://localhost:8080/health
http://localhost:8081/health/ready
http://localhost:8082/health/ready
```

## Parar

```bash
docker compose down
```

Os volumes dos bancos são preservados.

## Reiniciar do zero

```bash
docker compose down --volumes --remove-orphans
```

Esse comando remove definitivamente os dados locais dos dois bancos.
