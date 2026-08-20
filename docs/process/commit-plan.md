# Plano de commits do MVP

Os commits serão montados por responsabilidade depois que o MVP estiver executável. A ordem abaixo é provisória e deve preservar build e testes sempre que possível.

| Ordem | Commit                                          | Conteúdo                                            |
| ----- | ----------------------------------------------- | --------------------------------------------------- |
| 1     | `chore: initialize project structure`           | arquivos-base, workspace e regras do repositório    |
| 2     | `docs: define architecture and domain rules`    | specs, ADRs, Mermaid e estratégia de testes         |
| 3     | `feat(inventory): add product management`       | domínio, aplicação, HTTP e persistência de produtos |
| 4     | `feat(inventory): add atomic stock consumption` | consumo, concorrência, ledger e idempotência        |
| 5     | `feat(billing): add invoice management`         | notas, itens, sequência e persistência              |
| 6     | `build: add docker development stack`           | Dockerfiles, Compose, health checks e migrations    |
| 7     | `feat(billing): add resilient invoice closing`  | orquestração HTTP, idempotência e recuperação       |
| 8     | `feat(web): add product and invoice flows`      | Angular e design system usado pelo MVP              |
| 9     | `test: add integration and e2e coverage`        | integração, concorrência, falhas e Playwright       |
| 10    | `docs: add setup and presentation guide`        | execução, arquitetura final e roteiro do vídeo      |

## Regras

- assunto curto em Conventional Commits;
- corpo somente quando acrescentar contexto necessário;
- referência à spec no corpo quando aplicável;
- sem assinatura de IA ou coautoria artificial;
- sem datas manipuladas;
- sem commits genéricos como `update files`;
- sem dividir uma mudança apenas para simular atividade temporal.

O plano deve ser atualizado quando uma mudança não se encaixar de forma limpa nesses grupos.
