# Escopo fiscal brasileiro

## Objetivo

Representar corretamente o fluxo operacional brasileiro sem declarar que o documento simplificado do desafio é uma NF-e juridicamente autorizada.

## Linguagem do produto

- `Nota fiscal` é o termo de negócio usado no desafio.
- `Documento para impressão` é a saída local do MVP.
- `NF-e autorizada` só pode ser usada quando existir autorização fiscal oficial.
- O documento local deve exibir claramente `SEM VALOR FISCAL` enquanto não houver integração autorizadora.

## Modelo preparado

```mermaid
flowchart LR
    Invoice[Nota do domínio] --> FiscalDocument[Documento fiscal normalizado]
    FiscalDocument --> Gateway[FiscalGateway]
    Gateway --> Local[LocalFiscalGateway]
    Gateway -. evolução futura .-> NFe[NF-e / SEFAZ]
    Gateway -. evolução futura .-> NFSe[NFS-e]
```

O domínio não conhece XML, certificado, endpoint governamental ou fornecedor fiscal. Essas responsabilidades pertencem a adapters do `FiscalGateway`.

## MVP do desafio

- numeração sequencial;
- status aberta e fechada;
- itens e quantidades;
- consumo de estoque;
- fechamento idempotente;
- visualização imprimível;
- identificação clara de documento demonstrativo.

## Fora do MVP

- cálculo tributário real;
- NCM, CFOP, CST ou CSOSN sem regra formal aprovada;
- assinatura digital;
- certificado A1 ou A3;
- geração e validação de XML fiscal;
- autorização, rejeição, contingência e cancelamento em ambiente oficial;
- DANFE apresentado como documento autorizado.

## Evolução fiscal real

Antes de implementar uma integração real, a spec precisa definir:

- tipo documental e modelo;
- emitente, destinatário e endereços;
- natureza da operação;
- itens, unidades, valores e tributos;
- regras por regime tributário;
- schemas e notas técnicas vigentes;
- certificado e assinatura;
- autorização, rejeição, consulta, cancelamento e contingência;
- armazenamento seguro do XML e protocolo.

As regras devem ser verificadas na documentação governamental vigente no momento da implementação.
