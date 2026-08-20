---
id: SPEC-INV-002
title: Consume stock
status: APPROVED
owner: inventory
depends_on: [SPEC-INV-001]
---

# Consumir estoque

## Objetivo

Consumir, de forma atômica e idempotente, os produtos de uma nota.

## Entrada

- identificador da nota;
- chave de idempotência;
- produtos e quantidades.

## Invariantes

- toda quantidade é positiva;
- a chave de idempotência possui de 1 a 255 caracteres;
- a lista possui de 1 a 100 produtos antes da consolidação;
- produtos repetidos são consolidados;
- a consolidação rejeita soma de quantidades que exceda o limite de `int64`;
- nenhum saldo fica negativo;
- falta de saldo em um item desfaz todo o consumo;
- a mesma chave e o mesmo conteúdo produzem um único efeito;
- a mesma chave com conteúdo diferente é rejeitada.

## Concorrência

As atualizações usam condição atômica `balance >= quantity`. Os produtos são processados por ID para manter ordem de lock determinística.

## Critérios de aceite

```gherkin
Given um produto com saldo 1
And duas notas solicitando uma unidade simultaneamente
When os consumos forem executados
Then apenas um consumo deve ser confirmado
And o outro deve ser rejeitado por falta de estoque
And o saldo final deve ser 0
```

```gherkin
Given um consumo concluído
When a mesma chave e o mesmo conteúdo forem enviados novamente
Then a operação deve ser aceita sem novo movimento
```
