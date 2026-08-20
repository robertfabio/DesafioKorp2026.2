---
id: SPEC-BIL-004
title: Get invoice
status: APPROVED
owner: billing
depends_on: [SPEC-BIL-001]
---

# Consultar nota

## Objetivo

Consultar uma nota persistida por identificador para revisar, retomar ou imprimir o documento.

## Invariantes

- a consulta não altera o estado da nota;
- itens retornam os snapshots armazenados pelo Billing;
- o estado de processamento atual é sempre retornado;
- uma nota inexistente responde `404` sem expor detalhes internos;
- o cliente não precisa carregar a lista de notas para abrir um detalhe.

## Critérios de aceite

```gherkin
Given uma nota persistida com itens
When o detalhe for consultado pelo identificador
Then a nota, seus snapshots e seu estado de processamento devem ser retornados
```
