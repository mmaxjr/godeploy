# GoDeploy

CLI em Go para validar, construir e verificar aplicações Docker.

## Uso

Copie `godeploy.example.json` para `godeploy.json` e ajuste os valores.

```text
go run . validate
go run . build
go run . --dry-run build
go run . --dry-run rollback
go run . health
```

Use `--dry-run` with `build` to inspect the Docker command without running it.
Use `rollback` to retag `previous_image` as the active `image`; use `--dry-run`
first to inspect the operation.

## Configuração

`image` é obrigatório. `previous_image` é obrigatório para rollback.
`dockerfile` usa `Dockerfile`, `context` usa `.`, e
`timeout_seconds` usa 10 segundos quando não são informados.

`validate` verifica a imagem, o Dockerfile e o Docker disponível. `build`
cria a imagem com Docker. `health` consulta o endereço definido em
`healthcheck` e falha quando a resposta não tem status de sucesso.

Erros de arquivo ou JSON inválido são mostrados antes de qualquer comando
Docker ser executado.
