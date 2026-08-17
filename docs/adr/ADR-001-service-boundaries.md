# ADR-001: Limites dos serviços

- Status: aceita
- Data: 2026-08-16

## Contexto

O desafio exige ao menos um serviço de estoque e um serviço de faturamento. O fechamento de uma nota afeta os dois domínios.

## Decisão

`inventory` será proprietário de produtos, saldos e movimentações. `billing` será proprietário de notas, itens, numeração e fechamento. Cada serviço terá banco e migrations próprios. A integração ocorrerá somente por contratos HTTP ou eventos.

## Consequências

- falhas e deploys ficam isolados por domínio;
- consistência entre serviços é eventual no fechamento;
- não são permitidos joins nem consultas entre bancos;
- o fluxo distribuído exige idempotência e recuperação explícitas.
