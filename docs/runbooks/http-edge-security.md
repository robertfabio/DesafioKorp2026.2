# Segurança HTTP na borda

## Escopo

O Caddy é a única entrada HTTP do ambiente composto. A política em `infra/caddy/Caddyfile` vale tanto para os arquivos do Angular quanto para as respostas das APIs encaminhadas pelo proxy.

| Controle | Proteção |
| --- | --- |
| `Content-Security-Policy` | Restringe scripts, conexões, imagens, fontes, formulários e objetos à aplicação. Também bloqueia incorporação por terceiros. |
| `X-Content-Type-Options: nosniff` | Impede interpretação de conteúdo com tipo diferente do declarado. |
| `X-Frame-Options: DENY` | Bloqueia framing em navegadores que não aplicam `frame-ancestors`. |
| `Referrer-Policy` | Evita enviar caminho e parâmetros para outra origem. |
| `Permissions-Policy` | Desabilita câmera, geolocalização e microfone, não utilizados pelo produto. |
| remoção de `Server` | Não divulga a implementação do proxy nas respostas. |

O CSP não permite scripts arbitrários inline nem origens externas. O único handler inline aceito é o `onload` gerado pelo otimizador de CSS do Angular, autorizado pelo hash exato em `script-src-attr`; alterações nesse código deixam de executar automaticamente. `style-src 'unsafe-inline'` é mantido porque o Angular injeta estilos encapsulados durante a execução. APIs e assets usam a mesma origem, portanto `connect-src 'self'` é suficiente.

TLS e HSTS dependem do domínio e do terminador TLS do ambiente de publicação. Eles não são habilitados no Compose local, que atende deliberadamente por HTTP em `localhost:8080`.

## Verificação

Suba ou reconstrua a aplicação para incorporar o Caddyfile:

```powershell
docker compose up --build --wait
```

Execute a verificação de uma resposta estática e de uma resposta encaminhada ao Inventory:

```powershell
.\infra\caddy\security-headers.test.ps1
```

Para validar outro endereço:

```powershell
.\infra\caddy\security-headers.test.ps1 -BaseUri https://exemplo.com
```

Em automações Linux com PowerShell 7, execute o mesmo arquivo com `pwsh -File`.

O teste falha se algum valor esperado mudar, se o proxy expuser o header `Server` ou se uma das rotas não responder com HTTP 200.
