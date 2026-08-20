---
id: SPEC-BIL-003
title: Close invoice
status: APPROVED
owner: billing
depends_on: [SPEC-BIL-002, SPEC-INV-002]
---

# Fechar nota

## Objetivo

Consumir o estoque de todos os itens e fechar a nota antes de liberar seu documento para impressão.

## Fluxo

1. O Billing reserva o fechamento e torna os itens imutáveis.
2. O Billing solicita ao Inventory um consumo atômico com chave de idempotência determinística por nota.
3. O Billing fecha a nota somente depois da confirmação do Inventory.
4. Se o Inventory falhar, a nota permanece aberta e a mesma solicitação pode ser repetida com segurança.

## Invariantes

- apenas uma nota aberta e com ao menos um item pode iniciar o fechamento;
- itens não podem mudar depois que o primeiro fechamento foi iniciado;
- todos os itens são consumidos de forma atômica;
- repetir a solicitação não gera outra baixa de estoque;
- a nota só fica `CLOSED` depois da confirmação do Inventory;
- uma falha mantém a nota `OPEN` e registra o processamento como `FAILED`;
- apenas falhas marcadas como recuperáveis permitem retentativa imediata;
- uma nota fechada nunca volta para aberta;
- o documento para impressão só fica disponível para nota fechada.

## Integração

O MVP usa uma chamada HTTP síncrona e idempotente entre Billing e Inventory. A chave enviada ao Inventory é derivada do identificador imutável da nota. RabbitMQ, outbox, inbox e atualização por SSE permanecem como evolução posterior e não fazem parte deste contrato.

## Critérios de aceite

```gherkin
Given uma nota aberta com itens e saldo suficiente
When o fechamento for solicitado
Then o Inventory deve consumir todos os itens
And a nota deve ficar fechada
And o documento para impressão deve ser liberado
```

```gherkin
Given uma solicitação cujo Inventory está indisponível
When o fechamento falhar
Then a nota deve continuar aberta
And o usuário deve receber uma mensagem que permita nova tentativa
When a mesma solicitação for repetida após a recuperação do Inventory
Then a nota deve ser fechada
And cada item deve possuir uma única baixa de estoque
```

```gherkin
Given duas notas disputando a última unidade de um produto
When ambas forem fechadas simultaneamente
Then apenas uma nota deve ser fechada
And a outra deve permanecer aberta com falha por saldo insuficiente
And o saldo final deve ser zero
```
