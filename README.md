# Go Chain Activity Indexer

A small Go backend service that syncs wallet activity from an Etherscan-compatible API and exposes it through a REST API.

This is designed as a portfolio project for Go backend roles in crypto infrastructure, exchange API integrations, wallet tooling, and Web3 data products.

## Why This Project Matters

Many crypto backend jobs are not about writing smart contracts. They are about reliable services that read blockchain data, normalize it, persist it, and expose clean APIs to product teams.

This project demonstrates:

- Go HTTP service design with the standard library
- API provider integration with timeouts and context propagation
- React dashboard for wallet sync and transaction inspection
- Wallet transaction normalization
- JSONL persistence with idempotent upsert behavior
- REST endpoints for sync, transaction lookup, and wallet summaries
- Unit tests for storage, service, and HTTP layers
- Offline demo mode for local development without API keys

## Architecture

```text
cmd/indexer              Application entrypoint
internal/httpapi         REST handlers and routing
internal/service         Wallet sync and query use cases
internal/provider        Etherscan-compatible provider and mock provider
internal/store           JSONL file store with idempotent upsert
internal/domain          Core transaction models
web/                     React dashboard inspired by React Bits UI patterns
docs/API.md              Example requests
```

## Quick Start

Run without any API key. The service will use mock blockchain data:

```bash
go run ./cmd/indexer
```

Sync a wallet:

```bash
curl -X POST http://localhost:8080/api/v1/sync \
  -H 'Content-Type: application/json' \
  -d '{"address":"0x742d35cc6634c0532925a3b844bc454e4438f44e","chain":"ethereum","limit":10}'
```

Read the wallet summary:

```bash
curl 'http://localhost:8080/api/v1/wallets/0x742d35cc6634c0532925a3b844bc454e4438f44e/summary?chain=ethereum'
```

Run the React dashboard:

```bash
cd web
npm install
npm run dev
```

Open `http://localhost:5173`.

The dashboard uses local React Bits-inspired components: spotlight cards, split headline animation, shiny text, and count-up style stats.

If npm registry DNS is unstable, use:

```bash
npm install --registry=https://registry.npmmirror.com
```

## Configuration

Copy the example file:

```bash
cp .env.example .env
```

Environment variables:

| Name | Default | Description |
| --- | --- | --- |
| `HTTP_ADDR` | `:8080` | HTTP listen address |
| `DATA_PATH` | `data/transactions.jsonl` | Local JSONL persistence path |
| `ETHERSCAN_API_KEY` | empty | Enables live Etherscan API sync when set |
| `ETHERSCAN_BASE_URL` | `https://api.etherscan.io/api` | Etherscan-compatible endpoint |
| `REQUEST_TIMEOUT_SECONDS` | `12` | Provider request timeout |

## API

See [`docs/API.md`](docs/API.md).

Core endpoints:

- `GET /healthz`
- `POST /api/v1/sync`
- `GET /api/v1/wallets/{address}/transactions`
- `GET /api/v1/wallets/{address}/summary`
- `GET /api/v1/transactions/{hash}`

## Tests

```bash
go test ./...
```

Build the frontend:

```bash
cd web
npm run build
```

## Docker

```bash
docker build -t go-chain-activity-indexer .
docker run --rm -p 8080:8080 go-chain-activity-indexer
```

## Roadmap

- Add PostgreSQL storage
- Add background scheduled sync
- Add ERC-20 decimal normalization
- Add BaseScan and PolygonScan presets
- Add Prometheus metrics
- Add OpenAPI spec
- Add Docker Compose with Postgres
- Serve the built React app from the Go server in production mode

## Portfolio Positioning

Use this project when applying for:

- Go backend developer
- Crypto API integration engineer
- Wallet backend engineer
- Blockchain data/indexer engineer
- Exchange or trading platform backend roles

It pairs well with a smart contract project because it shows the backend side of Web3: data ingestion, API design, persistence, and operational thinking.
