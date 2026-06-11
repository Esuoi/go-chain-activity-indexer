package main

import (
	"log"
	"net/http"

	"github.com/2hevva/go-chain-activity-indexer/internal/config"
	"github.com/2hevva/go-chain-activity-indexer/internal/httpapi"
	"github.com/2hevva/go-chain-activity-indexer/internal/provider"
	"github.com/2hevva/go-chain-activity-indexer/internal/service"
	"github.com/2hevva/go-chain-activity-indexer/internal/store"
)

func main() {
	cfg := config.FromEnv()

	var chainProvider provider.ChainProvider
	if cfg.EtherscanKey == "" {
		log.Println("ETHERSCAN_API_KEY is empty; using mock provider for local demo")
		chainProvider = provider.MockProvider{}
	} else {
		chainProvider = provider.NewEtherscanProvider(cfg.EtherscanURL, cfg.EtherscanKey, cfg.RequestTimeout)
	}

	fileStore := store.NewFileStore(cfg.DataPath)
	indexer := service.NewIndexer(chainProvider, fileStore)
	server := &http.Server{
		Addr:    cfg.Addr,
		Handler: httpapi.NewRouter(indexer),
	}

	log.Printf("chain activity indexer listening on %s", cfg.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}
