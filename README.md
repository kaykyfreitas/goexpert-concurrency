# Fechamento automático de leilões

Sistema de leilões em Go com MongoDB. Ao criar um leilão, uma Goroutine espera o tempo configurado e atualiza o status no banco de `Active` (`0`) para `Completed` (`1`), sem intervenção manual.

A criação de leilão e de lances já vinha pronta no laboratório. A validação de lance em leilão fechado também. Esta entrega adiciona o agendamento do fechamento em `internal/infra/database/auction/create_auction.go`.

## Configuração de tempo

As variáveis ficam em `cmd/auction/.env`:

| Variável | Função | Padrão |
| --- | --- | --- |
| `AUCTION_DURATION` | Tempo em que o leilão permanece aberto | `5m` se nenhuma duração válida for informada |
| `AUCTION_INTERVAL` | Fallback usado se `AUCTION_DURATION` estiver vazia ou inválida | `20s` no `.env` do projeto |
| `BATCH_INSERT_INTERVAL` | Intervalo máximo para gravar o lote de lances | `20s` |
| `MAX_BATCH_SIZE` | Tamanho do lote de lances | `4` |
| `MONGODB_URL` | URI do MongoDB | `mongodb://admin:admin@mongodb:27017/auctions?authSource=admin` |
| `MONGODB_DB` | Nome do banco | `auctions` |

O valor segue o formato de `time.ParseDuration`: `20s`, `1m`, `1h`.

A mesma duração fecha o leilão no banco e recusa lances depois do prazo.

## Executar com Docker

É necessário Docker e Docker Compose.

```bash
docker compose up --build
```

A API sobe em `http://localhost:8080`. O MongoDB fica em `localhost:27017`.

## Verificar o fechamento automático

1. Crie um leilão:

```bash
curl -i -X POST http://localhost:8080/auction \
  -H "Content-Type: application/json" \
  -d '{
    "product_name": "Notebook Gamer",
    "category": "Eletronicos",
    "description": "Notebook gamer usado em bom estado",
    "condition": 1
  }'
```

2. Liste os leilões e copie o `id`. O `status` deve ser `0` (aberto):

```bash
curl -s "http://localhost:8080/auction?status=0"
```

3. Aguarde o tempo de `AUCTION_DURATION` (20s no `.env` padrão).

4. Consulte o leilão pelo `id`. O `status` deve ser `1` (fechado):

```bash
curl -s http://localhost:8080/auction/<id>
```

## Teste automatizado

O teste em `internal/infra/database/auction/create_auction_test.go` cria um leilão com `AUCTION_DURATION=1s`, confirma que ele nasce aberto, espera o prazo e verifica se o status mudou para fechado.

Suba o MongoDB e rode o teste:

```bash
docker compose up -d mongodb
go test ./internal/infra/database/auction/ -v
```

Se o MongoDB não estiver acessível, o teste é ignorado.
