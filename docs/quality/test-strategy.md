# Estratégia de testes

## Pirâmide

```mermaid
flowchart BT
    Unit[Unitários: entidades e casos de uso]
    Integration[Integração: PostgreSQL, HTTP e RabbitMQ]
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
- outbox, inbox, confirmação, redelivery e DLQ.

## E2E

1. cadastrar produto;
2. criar nota;
3. adicionar produtos;
4. fechar a nota;
5. acompanhar processamento;
6. imprimir;
7. confirmar baixa de estoque.

## Cenários críticos

- duas notas disputam o último item: um sucesso, uma rejeição e saldo zero;
- comando repetido: um único efeito de negócio;
- Inventory indisponível: operação permanece rastreável e conclui após recuperação;
- consumer cai depois do commit: redelivery não duplica o movimento.
