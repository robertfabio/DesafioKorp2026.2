# ADR-002: Clean Architecture pragmática em Go

- Status: aceita
- Data: 2026-08-16

## Contexto

As regras de estoque e faturamento precisam ser testáveis sem infraestrutura e protegidas de detalhes dos frameworks.

## Decisão

Cada serviço será dividido em `domain`, `application`, `ports` e `adapters`. Interfaces existirão apenas nos limites que precisam de substituição. Não haverá camada ou abstração sem consumidor real.

## Consequências

- invariantes podem ser exercitadas em testes unitários rápidos;
- adapters podem evoluir sem contaminar o domínio;
- a equipe deve evitar duplicar modelos e criar interfaces especulativas.
