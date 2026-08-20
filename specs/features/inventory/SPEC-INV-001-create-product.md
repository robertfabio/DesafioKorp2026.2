---
id: SPEC-INV-001
title: Create product
status: APPROVED
owner: inventory
---

# Criar produto

## Objetivo

Cadastrar um produto para uso posterior em notas.

## Entrada

- código;
- descrição;
- saldo inicial.

## Invariantes

- código normalizado não vazio, único e com até 64 caracteres;
- descrição não vazia e com até 255 caracteres;
- saldo inicial maior ou igual a zero.

## Resultado

O produto é criado e um movimento `INITIAL` registra seu saldo inicial.

## Critérios de aceite

```gherkin
Given dados válidos e um código ainda não utilizado
When o produto for criado
Then o produto deve ser persistido
And seu saldo deve ser igual ao saldo inicial
And um movimento inicial deve existir
```

```gherkin
Given um código já cadastrado
When outro produto usar o mesmo código
Then a operação deve ser rejeitada como conflito
```
