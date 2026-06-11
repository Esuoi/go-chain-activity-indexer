package service

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/2hevva/go-chain-activity-indexer/internal/provider"
	"github.com/2hevva/go-chain-activity-indexer/internal/store"
)

func TestSyncWalletWithMockProvider(t *testing.T) {
	fileStore := store.NewFileStore(filepath.Join(t.TempDir(), "transactions.jsonl"))
	indexer := NewIndexer(provider.MockProvider{}, fileStore)

	result, err := indexer.SyncWallet(context.Background(), SyncRequest{
		Address: "0xAbC",
		Chain:   "ethereum",
		Limit:   10,
	})
	if err != nil {
		t.Fatalf("sync wallet: %v", err)
	}
	if result.Stored != 2 {
		t.Fatalf("stored = %d, want 2", result.Stored)
	}

	summary, err := indexer.Summary("0xabc", "ethereum")
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if summary.Total != 2 {
		t.Fatalf("summary total = %d, want 2", summary.Total)
	}
}

func TestSyncWalletRequiresAddress(t *testing.T) {
	fileStore := store.NewFileStore(filepath.Join(t.TempDir(), "transactions.jsonl"))
	indexer := NewIndexer(provider.MockProvider{}, fileStore)

	_, err := indexer.SyncWallet(context.Background(), SyncRequest{})
	if err == nil {
		t.Fatal("expected error for empty address")
	}
}
