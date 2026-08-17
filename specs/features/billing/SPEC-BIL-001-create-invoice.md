---
id: SPEC-BIL-001
title: Create invoice
status: APPROVED
owner: billing
---

# Criar nota

## Objetivo

Criar uma nota vazia, aberta e com numeração sequencial única.

## Invariantes

- o número é positivo e atribuído pelo Billing;
- a sequência não produz duplicidade sob concorrência;
- a nota nasce com status `OPEN`;
- uma nota nova não possui itens.

## Critérios de aceite

```gherkin
Given o contador iniciado em 1
When duas notas forem criadas
Then seus números devem ser 1 e 2
And ambas devem possuir status OPEN
```
