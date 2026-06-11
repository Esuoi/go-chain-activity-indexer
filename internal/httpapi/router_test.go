package httpapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/2hevva/go-chain-activity-indexer/internal/provider"
	"github.com/2hevva/go-chain-activity-indexer/internal/service"
	"github.com/2hevva/go-chain-activity-indexer/internal/store"
)

func TestRouterSyncAndRead(t *testing.T) {
	fileStore := store.NewFileStore(filepath.Join(t.TempDir(), "transactions.jsonl"))
	indexer := service.NewIndexer(provider.MockProvider{}, fileStore)
	handler := NewRouter(indexer)

	body := bytes.NewBufferString(`{"address":"0xabc","chain":"ethereum","limit":10}`)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/sync", body)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("sync status = %d, want %d, body=%s", response.Code, http.StatusAccepted, response.Body.String())
	}

	request = httptest.NewRequest(http.MethodGet, "/api/v1/wallets/0xabc/summary?chain=ethereum", nil)
	response = httptest.NewRecorder()

	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("summary status = %d, want %d, body=%s", response.Code, http.StatusOK, response.Body.String())
	}
}
