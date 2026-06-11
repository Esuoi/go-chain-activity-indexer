package service

import (
	"context"
	"errors"
	"strings"

	"github.com/2hevva/go-chain-activity-indexer/internal/domain"
	"github.com/2hevva/go-chain-activity-indexer/internal/provider"
	"github.com/2hevva/go-chain-activity-indexer/internal/store"
)

type Indexer struct {
	provider provider.ChainProvider
	store    *store.FileStore
}

type SyncRequest struct {
	Address string `json:"address"`
	Chain   string `json:"chain"`
	Limit   int    `json:"limit"`
}

type SyncResult struct {
	Address       string `json:"address"`
	Chain         string `json:"chain"`
	Stored        int    `json:"stored"`
	NativeFetched int    `json:"nativeFetched"`
	TokenFetched  int    `json:"tokenFetched"`
}

func NewIndexer(provider provider.ChainProvider, store *store.FileStore) *Indexer {
	return &Indexer{provider: provider, store: store}
}

func (i *Indexer) SyncWallet(ctx context.Context, request SyncRequest) (SyncResult, error) {
	address := strings.ToLower(strings.TrimSpace(request.Address))
	chain := strings.ToLower(strings.TrimSpace(request.Chain))
	limit := request.Limit

	if address == "" {
		return SyncResult{}, errors.New("address is required")
	}
	if chain == "" {
		chain = "ethereum"
	}
	if limit <= 0 || limit > 100 {
		limit = 25
	}

	nativeTransactions, err := i.provider.FetchNativeTransactions(ctx, chain, address, limit)
	if err != nil {
		return SyncResult{}, err
	}
	tokenTransfers, err := i.provider.FetchTokenTransfers(ctx, chain, address, limit)
	if err != nil {
		return SyncResult{}, err
	}

	merged := append(nativeTransactions, tokenTransfers...)
	if err := i.store.UpsertTransactions(merged); err != nil {
		return SyncResult{}, err
	}

	return SyncResult{
		Address:       address,
		Chain:         chain,
		Stored:        len(merged),
		NativeFetched: len(nativeTransactions),
		TokenFetched:  len(tokenTransfers),
	}, nil
}

func (i *Indexer) ListTransactions(wallet string, chain string, kind string, limit int) ([]domain.Transaction, error) {
	return i.store.ListTransactions(wallet, chain, kind, limit)
}

func (i *Indexer) GetTransaction(hash string) (domain.Transaction, bool, error) {
	return i.store.GetTransaction(hash)
}

func (i *Indexer) Summary(wallet string, chain string) (domain.WalletSummary, error) {
	return i.store.Summary(wallet, chain)
}
