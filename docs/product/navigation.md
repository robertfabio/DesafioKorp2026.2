# Navegação do produto

```mermaid
flowchart TD
    Dashboard --> Products[Produtos]
    Products --> ProductDetail[Detalhe do produto]
    Dashboard --> Invoices[Notas fiscais]
    Invoices --> InvoiceCreate[Nova nota]
    Invoices --> InvoiceDetail[Detalhe da nota]
    InvoiceDetail --> Print[Documento imprimível]
    Dashboard --> Operations[Operações]
    Dashboard --> Admin[Administração]
    Admin --> Health[Saúde do sistema]
    Admin --> Settings[Configurações]
```

## Situação das integrações

| Tela               | Estado                                                           |
| ------------------ | ---------------------------------------------------------------- |
| Dashboard          | produtos e notas reais                                           |
| Produtos           | cadastro e listagem reais                                        |
| Detalhe do produto | dados reais e histórico persistido de movimentos                  |
| Notas              | listagem persistida e status real                                |
| Nova nota          | criação e inclusão de itens reais                                |
| Detalhe da nota    | fechamento HTTP, indicador, erro recuperável e retentativa reais |
| Operações          | lista real derivada do estado de processamento das notas         |
| Impressão          | disponível apenas após fechamento; documento `SEM VALOR FISCAL`  |
| Saúde              | checks reais de Billing e Inventory                              |
| Configurações      | informações do ambiente                                          |

Auditoria e IA permanecem documentadas como roadmap e não aparecem na navegação do MVP enquanto não tiverem implementação executável.
