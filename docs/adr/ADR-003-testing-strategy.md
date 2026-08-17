# ADR-003: Estratégia de desenvolvimento e testes

- Status: aceita
- Data: 2026-08-16

## Contexto

O projeto será produzido com forte automação. Correção precisa ser demonstrada por testes e contratos, não por revisão superficial do código.

## Decisão

DDD leve orientará os limites e invariantes. TDD será obrigatório para regras de domínio e regressões. Repositórios e mensageria serão validados por integração com dependências reais. Playwright cobrirá os fluxos críticos de usuário.

## Consequências

- cada regra nasce com uma evidência automatizada;
- testes não podem depender de ordem ou dados compartilhados;
- a pirâmide prioriza testes unitários e de integração, mantendo poucos E2E de alto valor.
