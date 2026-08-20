---
id: SPEC-INV-003
title: List stock movements
status: APPROVED
owner: inventory
depends_on: [SPEC-INV-001, SPEC-INV-002]
---

# Consultar movimentações de estoque

## Objetivo

Exibir o histórico rastreável de um produto usando exclusivamente os movimentos persistidos pelo Inventory.

## Saída

Cada movimento informa:

- tipo e direção (`IN` ou `OUT`);
- quantidade absoluta e variação com sinal;
- saldo resultante;
- referência da nota, quando existente;
- data e hora em UTC.

## Invariantes

- `INITIAL` representa entrada e possui variação positiva ou zero;
- `OUT_INVOICE` representa saída e possui variação negativa;
- a referência da nota é nula no movimento inicial;
- nenhum dado fiscal é sintetizado a partir da referência;
- a ordem é decrescente por ocorrência e identificador;
- a página começa em 1 e contém de 1 a 100 itens.

## Critérios de aceite

```gherkin
Given um produto criado com saldo inicial 5
And uma nota consumiu 2 unidades desse produto
When seu histórico for consultado
Then a baixa da nota deve aparecer antes do movimento inicial
And as variações devem ser -2 e +5
And os saldos resultantes devem ser 3 e 5
And apenas a baixa deve referenciar a nota
```

```gherkin
Given um identificador de produto inexistente
When seu histórico for consultado
Then a API deve responder que o produto não foi encontrado
```
