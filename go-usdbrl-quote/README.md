# Cotação USD/BRL — Client/Server (Go)

Dois programas em Go:

- **server**: expõe `GET /cotacao` na porta **8080**, consome AwesomeAPI e registra no SQLite
- **client**: chama o server e salva `cotacao.txt` no formato `Dólar: {valor}`

## Timeouts obrigatórios (context)

- Server:
  - **200ms** para chamar a API externa (AwesomeAPI)
  - **10ms** para persistir no SQLite
  - os dois contextos logam erro em caso de deadline exceeded
- Client:
  - **300ms** para obter resposta do server
  - loga erro em caso de deadline exceeded

## Rodar local

Terminal 1:
```bash
go run ./cmd/server
```

Terminal 2:
```bash
go run ./cmd/client
```

Isso gera:
- `cotacao.txt`
- `cotacoes.db`

## Rodar com Docker Compose

```bash
docker compose up --build
```

## Testes

```bash
go test ./...
```
