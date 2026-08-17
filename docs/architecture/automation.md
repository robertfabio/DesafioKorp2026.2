# Arquitetura de automação

```mermaid
flowchart LR
    User[Operador] --> Web[Angular]
    Web --> Automation[Automation Service]
    Automation --> OpenAI[OpenAI Responses API]
    OpenAI -. MCP remoto HTTPS .-> MCP[NFZIN MCP Server]
    Agent[Cliente MCP autorizado] --> MCP
    MCP --> Billing[Billing API]
    MCP --> Inventory[Inventory API]
    MCP --> Operations[Operations API]
    Automation --> Audit[(Automation Audit)]
    MCP --> Audit
```

## Fluxo de explicação

```mermaid
sequenceDiagram
    actor Operator
    participant Web
    participant Automation
    participant Billing
    participant OpenAI

    Operator->>Web: Explicar operação
    Web->>Automation: POST /explanations
    Automation->>Billing: buscar timeline sanitizada
    Billing-->>Automation: eventos públicos
    Automation->>OpenAI: Responses API
    OpenAI-->>Automation: explicação estruturada
    Automation->>Automation: validar schema e auditar
    Automation-->>Web: resumo e próximo passo
```

## Modos de execução

### Local

- `automation-service` pode usar a Responses API diretamente;
- o servidor MCP fica acessível na rede Docker para clientes locais;
- MCP remoto da OpenAI permanece desabilitado sem URL pública.

### Demonstração remota

- `MCP_PUBLIC_URL` usa HTTPS;
- autenticação OAuth ou token de curta duração;
- allowlist explícita de ferramentas;
- aprovação obrigatória para escritas;
- rate limit, timeouts e audit trail.
