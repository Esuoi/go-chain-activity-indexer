# API Reference

## Health

```bash
curl http://localhost:8080/healthz
```

## Sync A Wallet

When `ETHERSCAN_API_KEY` is empty, the service uses a mock provider so this command works offline.

```bash
curl -X POST http://localhost:8080/api/v1/sync \
  -H 'Content-Type: application/json' \
  -d '{"address":"0x742d35cc6634c0532925a3b844bc454e4438f44e","chain":"ethereum","limit":10}'
```

## List Transactions

```bash
curl 'http://localhost:8080/api/v1/wallets/0x742d35cc6634c0532925a3b844bc454e4438f44e/transactions?chain=ethereum&limit=10'
```

Filter by transfer kind:

```bash
curl 'http://localhost:8080/api/v1/wallets/0x742d35cc6634c0532925a3b844bc454e4438f44e/transactions?chain=ethereum&kind=token'
```

## Wallet Summary

```bash
curl 'http://localhost:8080/api/v1/wallets/0x742d35cc6634c0532925a3b844bc454e4438f44e/summary?chain=ethereum'
```

## Get Transaction

```bash
curl http://localhost:8080/api/v1/transactions/0xmocktoken001
```
