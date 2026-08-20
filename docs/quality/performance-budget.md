# Budget de performance

## Objetivo

Impedir crescimento silencioso do frontend sem transformar medições dependentes da máquina da CI em um gate instável.

## Baseline

O build de produção de 18 de agosto de 2026 gerou um bundle inicial de `299,22 kB` bruto e `81,19 kB` de transferência estimada.

## Gates

| Escopo                  |   Alerta |    Falha |
| ----------------------- | -------: | -------: |
| Bundle inicial          | `350 kB` | `400 kB` |
| Estilo de um componente |   `8 kB` |  `10 kB` |

O `npm run build` aplicado pela CI usa os budgets do Angular e falha acima do limite máximo. O intervalo até `400 kB` permite evolução controlada, mas exige que uma regressão superior a aproximadamente 34% do baseline seja tratada antes do merge.

## Decisão

Tempo de resposta absoluto não é usado como gate porque varia com hardware, carga do runner e aquecimento dos containers. A jornada Playwright continua verificando comportamento sobre a stack real, enquanto tamanho de artefato é determinístico e reproduzível.

## Smoke HTTP reproduzível

Com a stack saudável em `http://localhost:8080`, execute:

```powershell
Set-Location apps/web
npm run performance:smoke
```

O runner usa apenas APIs nativas do Node.js. Ele aquece a aplicação, alterna requisições GET concorrentes entre as listagens de produtos e notas, consome o corpo das respostas e apresenta throughput, p50, p95 e p99. O percentil usa o método _nearest rank_ sobre as latências individuais.

Parâmetros opcionais:

| Variável               |                        Padrão | Finalidade                                             |
| ---------------------- | ----------------------------: | ------------------------------------------------------ |
| `PERF_BASE_URL`        |       `http://localhost:8080` | Origem HTTP ou HTTPS a medir.                          |
| `PERF_PATHS`           | listagens de produtos e notas | Caminhos de leitura, separados por vírgula.            |
| `PERF_WARMUP_REQUESTS` |                          `20` | Requisições descartadas antes da medição; aceita zero. |
| `PERF_REQUESTS`        |                         `200` | Total de requisições medidas.                          |
| `PERF_CONCURRENCY`     |                          `10` | Máximo de requisições simultâneas.                     |
| `PERF_TIMEOUT_MS`      |                        `5000` | Timeout individual de rede.                            |

Exemplo de uma execução curta:

```powershell
$env:PERF_REQUESTS='50'
$env:PERF_CONCURRENCY='5'
npm run performance:smoke
```

Não existe limite absoluto de latência ou throughput nesse smoke. O processo falha apenas diante de configuração inválida, erro de rede, timeout ou resposta HTTP fora da faixa de sucesso. Os números servem para comparar regressões no mesmo ambiente, depois de aquecimento e com os mesmos parâmetros; resultados de máquinas distintas não são diretamente comparáveis.

## Baseline HTTP local

Registro de uma execução em 19 de agosto de 2026, às 00:10 (`America/Fortaleza`):

| Contexto   | Valor                                                                                       |
| ---------- | ------------------------------------------------------------------------------------------- |
| Execução   | Compose local em `http://localhost:8080`                                                    |
| Máquina    | Windows 11 `10.0.26100`, Intel Core i7-1165G7, 8 processadores lógicos, 15,7 GiB de memória |
| Runtime    | Node.js `v24.15.0`, Docker Engine `29.6.1`, Docker Compose `5.2.0`                          |
| Carga      | 20 requisições de aquecimento; 200 medidas; concorrência 10; timeout 5 segundos             |
| Rotas      | listagens paginadas de produtos e notas, alternadas                                         |
| Dados      | 20 produtos e 17 notas retornáveis no ambiente local                                        |
| Resultado  | 200 respostas de sucesso em `1.306,27 ms`                                                   |
| Throughput | `153,11 requests/s`                                                                         |
| Latência   | p50 `57,94 ms`; p95 `138,09 ms`; p99 `179,55 ms`                                            |

Esta baseline é uma fotografia factual de uma única execução local, não um SLA ou objetivo de aprovação. Para investigar uma regressão, repita o comando na mesma máquina, com o mesmo conjunto de dados, a mesma carga e sem outros trabalhos concorrentes antes de comparar os valores.
