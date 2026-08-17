# ADR-004: Limites de IA e MCP

- Status: aceita
- Data: 2026-08-17

## Contexto

O produto deve explicar operações e permitir automações sem delegar à IA decisões fiscais, concorrência de estoque ou transições críticas de negócio.

## Decisão

Será criado um `automation-service` separado dos bounded contexts Billing e Inventory.

O NFZIN oferecerá um servidor MCP com catálogo mínimo de ferramentas. Ferramentas de leitura serão habilitadas primeiro. Escritas exigirão aprovação do usuário, chave de idempotência e execução pelas APIs normais dos serviços.

A integração OpenAI usará a Responses API por um adapter. MCP remoto somente será habilitado quando `MCP_PUBLIC_URL` apontar para um endpoint HTTPS acessível e autenticado. A lista enviada ao modelo será limitada por `allowed_tools`.

## Autoridade

A IA pode:

- explicar timelines sanitizadas;
- resumir falhas;
- localizar produtos, notas e operações;
- sugerir próximos passos;
- preparar rascunhos sujeitos a confirmação.

A IA não pode:

- calcular ou inventar tributos;
- autorizar NF-e ou NFS-e;
- modificar saldo diretamente;
- fechar ou cancelar nota sem aprovação;
- executar SQL;
- acessar secrets ou payloads não sanitizados;
- ignorar RBAC, idempotência ou auditoria.

## Consequências

- automação não compromete invariantes dos serviços;
- cada chamada de ferramenta gera audit trail;
- escrita possui maior latência por exigir aprovação;
- MCP remoto depende de exposição HTTPS e autenticação adequadas;
- o sistema continua funcional sem provedor de IA.
