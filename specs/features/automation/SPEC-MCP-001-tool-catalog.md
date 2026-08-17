---
id: SPEC-MCP-001
title: NFZIN MCP tool catalog
status: APPROVED
owner: automation
---

# Catálogo MCP

## Ferramentas de leitura

| Ferramenta | Finalidade | Papel mínimo |
|---|---|---|
| `nfzin_list_products` | buscar produtos e saldos | VIEWER |
| `nfzin_get_product` | consultar produto e movimentos | VIEWER |
| `nfzin_list_invoices` | buscar notas | VIEWER |
| `nfzin_get_invoice` | consultar nota e timeline | VIEWER |
| `nfzin_get_operation` | consultar processamento | VIEWER |
| `nfzin_system_health` | consultar saúde sanitizada | ADMIN |

## Ferramentas de escrita

| Ferramenta | Aprovação | Idempotência | Papel mínimo |
|---|---|---|---|
| `nfzin_create_invoice_draft` | obrigatória | obrigatória | BILLING |
| `nfzin_add_invoice_item` | obrigatória | obrigatória | BILLING |
| `nfzin_retry_operation` | obrigatória | obrigatória | ADMIN |

## Restrições

- ferramentas não acessam bancos diretamente;
- toda execução passa pelas APIs de aplicação;
- argumentos usam schemas fechados, sem propriedades extras;
- respostas possuem limite de registros e tamanho;
- ferramentas de escrita nunca usam aprovação `never`;
- cada execução registra usuário, ferramenta, argumentos sanitizados, resultado e correlação.
