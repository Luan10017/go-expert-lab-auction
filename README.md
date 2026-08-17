# Labs Auction - Fechamento automático de leilões

Este repositório contém a implementação do exercício: fechamento automático de leilões usando Goroutines.

**Requisitos**
- Docker / Docker Compose (para executar o MongoDB de teste)
- Go 1.20+

**Variáveis de ambiente importantes**
- `MONGODB_URL` — URL de conexão com o MongoDB (ex.: `mongodb://localhost:27017`).
- `MONGODB_DB` — nome do database a ser usado em testes e execução.
- `AUCTION_INTERVAL` — duração do leilão (ex.: `1s`, `30s`, `5m`). O código usa essa variável para agendar o fechamento automático.

**Como o teste decide `AUCTION_INTERVAL`**
- Primeiro verifica se `AUCTION_INTERVAL` está definida no ambiente do processo.
- Se não estiver, o teste tenta carregar `cmd/auction/.env` (via `godotenv`) e usar o valor definido lá.
- Se ainda não houver valor, o teste usa um fallback de `1s` para manter os testes rápidos por padrão.

Isso significa que, se `cmd/auction/.env` contém `AUCTION_INTERVAL=10m`, o teste respeitará esse valor — portanto execução direta do teste pode aguardar vários minutos. Para testes rápidos localmente, exporte/override `AUCTION_INTERVAL` ao rodar os testes.

## Instruções rápidas

1. Subir o MongoDB com Docker Compose (o `docker-compose.yml` expõe a porta `27017`):

```bash
docker-compose up -d mongodb
```

2. Rodar o teste de integração rapidamente (override das variáveis, recomendado para desenvolvimento local):

```bash
AUCTION_INTERVAL=1s MONGODB_URL="mongodb://admin:admin@localhost:27017/auctions_test?authSource=admin" MONGODB_DB=auctions_test \
  go test ./internal/infra/database/auction -run TestAuctionAutoClose -v
```

3. Rodar o teste respeitando o `cmd/auction/.env` (cuidado: `AUCTION_INTERVAL` pode ser `10m`):

```bash
# Inicia o MongoDB (expondo porta 27017)
docker-compose up -d mongodb

# Executa o teste — o teste tentará carregar cmd/auction/.env e usar AUCTION_INTERVAL
go test ./internal/infra/database/auction -run TestAuctionAutoClose -v
```

4. Rodar toda a suíte de testes (requer MongoDB disponível se testes de integração forem executados):

```bash
go test ./...
```

**Notas sobre conexão e credenciais**
- O `cmd/auction/.env` vem configurado com as credenciais `admin:admin` e `MONGODB_URL=mongodb://admin:admin@mongodb:27017/auctions?authSource=admin`. Quando executar os testes localmente contra o Mongo iniciado pelo `docker-compose` (porta `27017` exposta), use `MONGODB_URL` apontando para `localhost` como no exemplo acima.

## O que foi implementado

- **Fechamento automático:** ao criar um leilão, uma Goroutine é iniciada que aguarda o tempo definido em `AUCTION_INTERVAL` e atualiza o status do leilão para `Completed` no MongoDB.
- **Testes:** teste de integração adicionado para validar o comportamento (`internal/infra/database/auction/create_auction_test.go`). O teste carrega `cmd/auction/.env` quando `AUCTION_INTERVAL` não está definido e possui fallback curto (`1s`) para desenvolvimento rápido.

