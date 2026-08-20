---
id: SPEC-BIL-005
title: List invoices with pagination
status: APPROVED
owner: billing
depends_on: [SPEC-BIL-001]
---

# Listar notas com paginação

## Objetivo

Consultar notas persistidas em páginas explícitas, sem truncamento silencioso e preservando a ordem das mais recentes para as mais antigas.

## Invariantes

- `page` inicia em `1` e assume esse valor quando omitido;
- `pageSize` assume `20` quando omitido e aceita no máximo `100`;
- valores que gerem um deslocamento fora do intervalo de `int` são rejeitados antes do acesso ao repositório;
- a resposta sempre informa `items`, `page`, `pageSize` e `total`;
- `total` representa todas as notas persistidas, inclusive quando a página solicitada está vazia;
- notas são ordenadas por criação decrescente e identificador decrescente como desempate;
- a consulta não altera o estado das notas nem seus itens.

## Critérios de aceite

```gherkin
Given mais notas persistidas do que o tamanho de uma página
When uma página for consultada
Then somente os itens daquela página devem ser retornados
And o total de notas persistidas deve ser informado
And a ordenação deve manter as notas mais recentes primeiro
```

```gherkin
Given uma paginação inválida ou cujo deslocamento excede o intervalo suportado
When a listagem for solicitada
Then a API deve responder 400 com o tipo INVALID_PAGINATION
And o repositório não deve ser consultado
```
