package provider

import (
	"context"
	"strings"
	"time"

	"github.com/2hevva/go-chain-activity-indexer/internal/domain"
)

type MockProvider struct{}

func (MockProvider) FetchNativeTransactions(ctx context.Context, chain string, wallet string, limit int) ([]domain.Transaction, error) {
	_ = ctx
	transactions := []domain.Transaction{
		{
			Hash:        "0xmocknative001",
			Chain:       chain,
			Wallet:      strings.ToLower(wallet),
			From:        "0x1111111111111111111111111111111111111111",
			To:          strings.ToLower(wallet),
			ValueWei:    "250000000000000000",
			BlockNumber: 19220001,
			Timestamp:   time.Now().Add(-2 * time.Hour).UTC(),
			Direction:   "in",
			Kind:        "native",
		},
	}
	return capLimit(transactions, limit), nil
}

func (MockProvider) FetchTokenTransfers(ctx context.Context, chain string, wallet string, limit int) ([]domain.Transaction, error) {
	_ = ctx
	transactions := []domain.Transaction{
		{
			Hash:        "0xmocktoken001",
			Chain:       chain,
			Wallet:      strings.ToLower(wallet),
			From:        strings.ToLower(wallet),
			To:          "0x2222222222222222222222222222222222222222",
			ValueWei:    "125000000",
			TokenSymbol: "USDT",
			TokenName:   "Tether USD",
			Contract:    "0xdac17f958d2ee523a2206206994597c13d831ec7",
			BlockNumber: 19220111,
			Timestamp:   time.Now().Add(-40 * time.Minute).UTC(),
			Direction:   "out",
			Kind:        "token",
		},
	}
	return capLimit(transactions, limit), nil
}

func capLimit(transactions []domain.Transaction, limit int) []domain.Transaction {
	if limit <= 0 || limit >= len(transactions) {
		return transactions
	}
	return transactions[:limit]
}
