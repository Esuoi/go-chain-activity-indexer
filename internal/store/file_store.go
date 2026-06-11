package store

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/2hevva/go-chain-activity-indexer/internal/domain"
)

type FileStore struct {
	path string
	mu   sync.RWMutex
}

func NewFileStore(path string) *FileStore {
	return &FileStore{path: path}
}

func (s *FileStore) UpsertTransactions(transactions []domain.Transaction) error {
	if len(transactions) == 0 {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	current, err := s.readAllLocked()
	if err != nil {
		return err
	}

	byKey := make(map[string]domain.Transaction, len(current)+len(transactions))
	for _, tx := range current {
		byKey[key(tx)] = tx
	}
	for _, tx := range transactions {
		tx.Wallet = strings.ToLower(tx.Wallet)
		tx.From = strings.ToLower(tx.From)
		tx.To = strings.ToLower(tx.To)
		tx.Contract = strings.ToLower(tx.Contract)
		byKey[key(tx)] = tx
	}

	merged := make([]domain.Transaction, 0, len(byKey))
	for _, tx := range byKey {
		merged = append(merged, tx)
	}
	sortTransactions(merged)

	return s.writeAllLocked(merged)
}

func (s *FileStore) ListTransactions(wallet string, chain string, kind string, limit int) ([]domain.Transaction, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	transactions, err := s.readAllLocked()
	if err != nil {
		return nil, err
	}

	wallet = strings.ToLower(wallet)
	chain = strings.ToLower(chain)
	kind = strings.ToLower(kind)

	filtered := make([]domain.Transaction, 0)
	for _, tx := range transactions {
		if tx.Wallet != wallet {
			continue
		}
		if chain != "" && strings.ToLower(tx.Chain) != chain {
			continue
		}
		if kind != "" && strings.ToLower(tx.Kind) != kind {
			continue
		}
		filtered = append(filtered, tx)
	}

	sortTransactions(filtered)
	if limit > 0 && limit < len(filtered) {
		filtered = filtered[:limit]
	}

	return filtered, nil
}

func (s *FileStore) GetTransaction(hash string) (domain.Transaction, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	transactions, err := s.readAllLocked()
	if err != nil {
		return domain.Transaction{}, false, err
	}

	hash = strings.ToLower(hash)
	for _, tx := range transactions {
		if strings.ToLower(tx.Hash) == hash {
			return tx, true, nil
		}
	}

	return domain.Transaction{}, false, nil
}

func (s *FileStore) Summary(wallet string, chain string) (domain.WalletSummary, error) {
	transactions, err := s.ListTransactions(wallet, chain, "", 0)
	if err != nil {
		return domain.WalletSummary{}, err
	}

	summary := domain.WalletSummary{
		Wallet: strings.ToLower(wallet),
		Chain:  strings.ToLower(chain),
		Total:  len(transactions),
	}

	for _, tx := range transactions {
		if tx.Direction == "in" {
			summary.Incoming++
		}
		if tx.Direction == "out" {
			summary.Outgoing++
		}
		if tx.Kind == "native" {
			summary.NativeTransfers++
		}
		if tx.Kind == "token" {
			summary.TokenTransfers++
		}
		if tx.Timestamp.After(summary.LastSeenAt) {
			summary.LastSeenAt = tx.Timestamp
		}
	}

	return summary, nil
}

func (s *FileStore) readAllLocked() ([]domain.Transaction, error) {
	file, err := os.Open(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open store: %w", err)
	}
	defer file.Close()

	var transactions []domain.Transaction
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var tx domain.Transaction
		if err := json.Unmarshal(scanner.Bytes(), &tx); err != nil {
			return nil, fmt.Errorf("decode transaction: %w", err)
		}
		transactions = append(transactions, tx)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan store: %w", err)
	}

	return transactions, nil
}

func (s *FileStore) writeAllLocked(transactions []domain.Transaction) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}

	tempPath := s.path + ".tmp"
	file, err := os.Create(tempPath)
	if err != nil {
		return fmt.Errorf("create temp store: %w", err)
	}

	encoder := json.NewEncoder(file)
	for _, tx := range transactions {
		if err := encoder.Encode(tx); err != nil {
			file.Close()
			return fmt.Errorf("encode transaction: %w", err)
		}
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("close temp store: %w", err)
	}
	if err := os.Rename(tempPath, s.path); err != nil {
		return fmt.Errorf("replace store: %w", err)
	}

	return nil
}

func sortTransactions(transactions []domain.Transaction) {
	sort.Slice(transactions, func(i int, j int) bool {
		return transactions[i].Timestamp.After(transactions[j].Timestamp)
	})
}

func key(tx domain.Transaction) string {
	return strings.ToLower(tx.Chain) + ":" + strings.ToLower(tx.Hash) + ":" + tx.Kind + ":" + strings.ToLower(tx.Wallet)
}
