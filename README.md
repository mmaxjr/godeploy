# GoDeploy

CLI em Go para validar, construir e verificar aplicações Docker.

## Uso

Copie `godeploy.example.json` para `godeploy.json` e ajuste os valores.

```text
go run . validate
go run . build
go run . --dry-run build
go run . health
```

Use `--dry-run` with `build` to inspect the Docker command without running it.
