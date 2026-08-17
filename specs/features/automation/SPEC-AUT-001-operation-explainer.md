---
id: SPEC-AUT-001
title: Explain operation
status: APPROVED
owner: automation
---

# Explicar operação

## Objetivo

Converter uma timeline técnica sanitizada em explicação curta e acionável para o operador.

## Entrada

- identificador da operação;
- eventos sanitizados;
- códigos de erro públicos;
- duração de cada etapa;
- idioma do operador.

## Saída

- resumo;
- estado atual;
- causa provável baseada somente nos dados fornecidos;
- próximo passo seguro;
- indicação explícita quando não houver evidência suficiente.

## Invariantes

- nenhum secret, token, stack trace ou dado pessoal desnecessário é enviado;
- a resposta não altera estado;
- fatos não presentes na timeline não são apresentados como certeza;
- o produto continua utilizável quando a IA estiver indisponível;
- prompt, modelo, latência e tokens são auditados sem armazenar conteúdo sensível.

## Critérios de aceite

```gherkin
Given uma operação que aguarda o Inventory indisponível
When o operador solicitar uma explicação
Then a resposta deve informar que o processamento permanece pendente
And não deve recomendar repetir o fechamento
And deve indicar que a recuperação é automática quando o serviço retornar
```
