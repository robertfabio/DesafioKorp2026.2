# Navegação do produto

```mermaid
flowchart TD
    Dashboard --> Products[Produtos]
    Products --> ProductDetail[Detalhe do produto]
    Dashboard --> Invoices[Notas fiscais]
    Invoices --> InvoiceCreate[Nova nota]
    Invoices --> InvoiceDetail[Detalhe da nota]
    InvoiceDetail --> Operation[Progresso do fechamento]
    InvoiceDetail --> Print[Documento imprimível]
    Dashboard --> Operations[Operações]
    Dashboard --> Admin[Administração]
    Admin --> Health[Saúde do sistema]
    Admin --> Audit[Auditoria]
    Admin --> Settings[Configurações]
    Admin --> AI[Explicador por IA]
```

## Situação das integrações

| Tela | Estado |
|---|---|
| Dashboard | produtos e notas reais |
| Produtos | cadastro e listagem reais |
| Detalhe do produto | dados reais; ledger pendente |
| Notas | criação, listagem e itens reais |
| Nova nota | criação e inclusão de itens reais |
| Detalhe da nota | dados reais; fechamento pendente |
| Operações | estrutura pronta; Saga e SSE pendentes |
| Impressão | documento demonstrativo; fechamento pendente |
| Saúde | checks reais de Billing e Inventory |
| Auditoria | estrutura pronta; eventos pendentes |
| Explicador IA | estrutura desabilitada até existir timeline sanitizada |
| Configurações | informações do ambiente |
