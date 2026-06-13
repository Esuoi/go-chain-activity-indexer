package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/2hevva/go-chain-activity-indexer/internal/service"
)

type Router struct {
	indexer *service.Indexer
}

func NewRouter(indexer *service.Indexer) http.Handler {
	router := &Router{indexer: indexer}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", router.health)
	mux.HandleFunc("POST /api/v1/sync", router.sync)
	mux.HandleFunc("GET /api/v1/wallets/{address}/transactions", router.listTransactions)
	mux.HandleFunc("GET /api/v1/wallets/{address}/summary", router.summary)
	mux.HandleFunc("GET /api/v1/transactions/{hash}", router.getTransaction)
	mux.Handle("GET /", staticDashboard())

	return logging(cors(mux))
}

func (r *Router) health(w http.ResponseWriter, request *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}

func (r *Router) sync(w http.ResponseWriter, request *http.Request) {
	var payload service.SyncRequest
	if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	result, err := r.indexer.SyncWallet(request.Context(), payload)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusAccepted, result)
}

func (r *Router) listTransactions(w http.ResponseWriter, request *http.Request) {
	address := request.PathValue("address")
	query := request.URL.Query()
	limit, _ := strconv.Atoi(query.Get("limit"))

	transactions, err := r.indexer.ListTransactions(address, query.Get("chain"), query.Get("kind"), limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, transactions)
}

func (r *Router) summary(w http.ResponseWriter, request *http.Request) {
	address := request.PathValue("address")
	chain := request.URL.Query().Get("chain")

	summary, err := r.indexer.Summary(address, chain)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, summary)
}

func (r *Router) getTransaction(w http.ResponseWriter, request *http.Request) {
	hash := request.PathValue("hash")

	transaction, ok, err := r.indexer.GetTransaction(hash)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}

	writeJSON(w, http.StatusOK, transaction)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		startedAt := time.Now()
		next.ServeHTTP(w, request)
		log.Printf("%s %s %s", request.Method, request.URL.Path, time.Since(startedAt))
	})
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if request.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, request)
	})
}

func staticDashboard() http.Handler {
	if _, err := os.Stat("web-static/index.html"); err != nil {
		return http.NotFoundHandler()
	}
	return http.FileServer(http.Dir("web-static"))
}
