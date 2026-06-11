package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/2hevva/go-chain-activity-indexer/internal/domain"
)

func TestFileStoreUpsertAndSummary(t *testing.T) {
	dataPath := filepath.Join(t.TempDir(), "transactions.jsonl")
	store := NewFileStore(dataPath)

	wallet := "0xabc"
	transactions := []domain.Transaction{
		{
			Hash:        "0x1",
			Chain:       "ethereum",
			Wallet:      wallet,
			From:        "0xsender",
			To:          wallet,
			ValueWei:    "100",
			BlockNumber: 1,
			Timestamp:   time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC),
			Direction:   "in",
			Kind:        "native",
		},
		{
			Hash:        "0x2",
			Chain:       "ethereum",
			Wallet:      wallet,
			From:        wallet,
			To:          "0xreceiver",
			ValueWei:    "25",
			TokenSymbol: "USDT",
			BlockNumber: 2,
			Timestamp:   time.Date(2026, 1, 1, 11, 0, 0, 0, time.UTC),
			Direction:   "out",
			Kind:        "token",
		},
	}

	if err := store.UpsertTransactions(transactions); err != nil {
		t.Fatalf("upsert transactions: %v", err)
	}
	if err := store.UpsertTransactions(transactions); err != nil {
		t.Fatalf("upsert duplicate transactions: %v", err)
	}

	list, err := store.ListTransactions(wallet, "ethereum", "", 10)
	if err != nil {
		t.Fatalf("list transactions: %v", err)
	}
	if got, want := len(list), 2; got != want {
		t.Fatalf("len(list) = %d, want %d", got, want)
	}
	if got, want := list[0].Hash, "0x2"; got != want {
		t.Fatalf("newest hash = %s, want %s", got, want)
	}

	summary, err := store.Summary(wallet, "ethereum")
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if summary.Total != 2 || summary.Incoming != 1 || summary.Outgoing != 1 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	if summary.NativeTransfers != 1 || summary.TokenTransfers != 1 {
		t.Fatalf("unexpected transfer summary: %+v", summary)
	}
}

func TestFileStoreGetTransaction(t *testing.T) {
	dataPath := filepath.Join(t.TempDir(), "transactions.jsonl")
	store := NewFileStore(dataPath)

	if err := store.UpsertTransactions([]domain.Transaction{
		{
			Hash:      "0xabc123",
			Chain:     "ethereum",
			Wallet:    "0xwallet",
			Timestamp: time.Now().UTC(),
			Kind:      "native",
		},
	}); err != nil {
		t.Fatalf("upsert transactions: %v", err)
	}

	tx, ok, err := store.GetTransaction("0xABC123")
	if err != nil {
		t.Fatalf("get transaction: %v", err)
	}
	if !ok {
		t.Fatal("expected transaction to be found")
	}
	if tx.Hash != "0xabc123" {
		t.Fatalf("hash = %s, want 0xabc123", tx.Hash)
	}
}
