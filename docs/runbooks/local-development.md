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

## Fluxo principal

1. Abrir `Produtos`.
2. Cadastrar um produto com saldo `10`.
3. Confirmar que o produto aparece na tabela.
4. Abrir `Notas fiscais`.
5. Criar uma nota e adicionar `2` unidades do produto.
6. Revisar a nota e selecionar `Fechar e imprimir`.
7. Confirmar o indicador de processamento e o status `FECHADA`.
8. Abrir o documento marcado como `SEM VALOR FISCAL`.
9. Voltar a `Produtos` e confirmar que o saldo passou para `8`.

## Demonstrar falha e recuperação

Prepare outra nota aberta com item e execute:

```bash
docker compose stop inventory-api
```

Solicite o fechamento. A interface deve informar que o Inventory está indisponível, manter a nota aberta e oferecer nova tentativa. Depois execute:

```bash
docker compose start inventory-api
docker compose ps
```

Quando o Inventory estiver saudável, use `Tentar novamente`. A nota deve fechar e gerar uma única baixa. A chave idempotente também protege o caso em que o Inventory consumiu o estoque, mas a resposta ao Billing foi perdida.

## Testes de integração PostgreSQL

Com a stack iniciada e as migrations aplicadas:

```powershell
$env:INVENTORY_TEST_DATABASE_URL='postgres://inventory:inventory@localhost:5433/inventory?sslmode=disable'
$env:BILLING_TEST_DATABASE_URL='postgres://billing:billing@localhost:5434/billing?sslmode=disable'
go test ./services/inventory/...
go test ./services/billing/...
```

Os testes do Inventory reproduzem concorrência e idempotência; os do Billing validam o ciclo de reserva, falha, retentativa e conclusão.

Com a aplicação disponível em `http://localhost:8080`, execute a jornada de navegador:

```powershell
Set-Location apps/web
npx playwright install chromium
npm run test:e2e
```

Para outro endereço, defina `PLAYWRIGHT_BASE_URL` antes do comando.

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

Métricas HTTP no formato Prometheus:

```text
http://localhost:8081/metrics
http://localhost:8082/metrics
```

Cada resposta das APIs inclui `X-Request-ID`. Para correlacionar manualmente um fluxo nos dois serviços, envie um valor com até 128 caracteres alfanuméricos, `-`, `_`, `.` ou `:` e procure o mesmo identificador nos logs JSON:

```bash
curl -i -H "X-Request-ID: demo-fechamento-001" http://localhost:8082/api/v1/invoices
docker compose logs --tail=200 billing-api inventory-api
```

Um identificador ausente ou inválido é substituído por um UUID. As labels das métricas usam o padrão estático da rota, nunca IDs presentes na URL, para evitar cardinalidade sem limite.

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
