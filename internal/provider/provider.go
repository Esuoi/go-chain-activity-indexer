package provider

import (
	"context"

	"github.com/2hevva/go-chain-activity-indexer/internal/domain"
)

type ChainProvider interface {
	FetchNativeTransactions(ctx context.Context, chain string, wallet string, limit int) ([]domain.Transaction, error)
	FetchTokenTransfers(ctx context.Context, chain string, wallet string, limit int) ([]domain.Transaction, error)
}
