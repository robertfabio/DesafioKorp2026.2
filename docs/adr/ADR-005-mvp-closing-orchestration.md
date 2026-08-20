# ADR-005: Orquestração do fechamento no MVP

- Status: aceita
- Data: 2026-08-18

## Contexto

O desafio exige baixa de estoque, fechamento, feedback de falha e recuperação. O Inventory já protege consumo atômico, concorrência e idempotência. Introduzir broker, outbox, inbox, workers e SSE antes de completar a jornada principal aumentaria o número de pontos operacionais sem ser requisito da entrega.

## Decisão

O Billing orquestra o fechamento por HTTP síncrono no MVP. Ele bloqueia os itens, chama o endpoint idempotente do Inventory e só marca a nota como `CLOSED` após a confirmação da baixa. A chave `invoice-close:{invoiceId}` permite repetir a chamada quando a resposta se perde ou um serviço fica indisponível.

Uma falha deixa a nota `OPEN` com processamento `FAILED`. A interface informa que nenhum documento foi liberado e oferece nova tentativa. Itens permanecem imutáveis após o primeiro fechamento para preservar o conteúdo associado à chave idempotente.

## Consequências

- o fluxo obrigatório usa apenas componentes presentes no Compose;
- timeout ou perda de resposta não duplica a baixa;
- a recuperação é acionada por retentativa explícita do operador;
- não há processamento em segundo plano nem atualização por SSE no MVP;
- RabbitMQ, outbox, inbox e Saga exigem nova decisão e testes próprios antes de substituir este fluxo.
