---
id: SPEC-BIL-002
title: Add invoice item
status: APPROVED
owner: billing
depends_on: [SPEC-BIL-001, SPEC-INV-001]
---

# Adicionar item à nota

## Objetivo

Adicionar um produto existente e uma quantidade positiva a uma nota aberta.

## Invariantes

- o produto é obtido do Inventory pelo Billing;
- código e descrição são armazenados como snapshot;
- quantidade é positiva;
- a nota precisa estar `OPEN` com processamento `IDLE`;
- depois da primeira tentativa de fechamento os itens permanecem imutáveis, inclusive em caso de falha;
- o mesmo produto não pode aparecer duas vezes.

## Critérios de aceite

```gherkin
Given uma nota aberta, ainda não processada, e um produto existente
When o produto for adicionado com quantidade positiva
Then a nota deve armazenar o item e o snapshot do produto
```
