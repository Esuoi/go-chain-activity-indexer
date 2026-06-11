package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/2hevva/go-chain-activity-indexer/internal/domain"
)

type EtherscanProvider struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

func NewEtherscanProvider(baseURL string, apiKey string, timeout time.Duration) *EtherscanProvider {
	return &EtherscanProvider{
		baseURL: baseURL,
		apiKey:  apiKey,
		client:  &http.Client{Timeout: timeout},
	}
}

func (p *EtherscanProvider) FetchNativeTransactions(ctx context.Context, chain string, wallet string, limit int) ([]domain.Transaction, error) {
	values := url.Values{}
	values.Set("module", "account")
	values.Set("action", "txlist")
	values.Set("address", wallet)
	values.Set("startblock", "0")
	values.Set("endblock", "99999999")
	values.Set("page", "1")
	values.Set("offset", strconv.Itoa(limit))
	values.Set("sort", "desc")
	if p.apiKey != "" {
		values.Set("apikey", p.apiKey)
	}

	var response etherscanResponse[nativeTx]
	if err := p.get(ctx, values, &response); err != nil {
		return nil, err
	}

	transactions := make([]domain.Transaction, 0, len(response.Result))
	for _, tx := range response.Result {
		transactions = append(transactions, domain.Transaction{
			Hash:        tx.Hash,
			Chain:       chain,
			Wallet:      strings.ToLower(wallet),
			From:        strings.ToLower(tx.From),
			To:          strings.ToLower(tx.To),
			ValueWei:    tx.Value,
			BlockNumber: parseUint(tx.BlockNumber),
			Timestamp:   domain.ParseUnixSeconds(tx.TimeStamp),
			Direction:   direction(wallet, tx.From, tx.To),
			Kind:        "native",
		})
	}

	return transactions, nil
}

func (p *EtherscanProvider) FetchTokenTransfers(ctx context.Context, chain string, wallet string, limit int) ([]domain.Transaction, error) {
	values := url.Values{}
	values.Set("module", "account")
	values.Set("action", "tokentx")
	values.Set("address", wallet)
	values.Set("startblock", "0")
	values.Set("endblock", "99999999")
	values.Set("page", "1")
	values.Set("offset", strconv.Itoa(limit))
	values.Set("sort", "desc")
	if p.apiKey != "" {
		values.Set("apikey", p.apiKey)
	}

	var response etherscanResponse[tokenTx]
	if err := p.get(ctx, values, &response); err != nil {
		return nil, err
	}

	transactions := make([]domain.Transaction, 0, len(response.Result))
	for _, tx := range response.Result {
		transactions = append(transactions, domain.Transaction{
			Hash:        tx.Hash,
			Chain:       chain,
			Wallet:      strings.ToLower(wallet),
			From:        strings.ToLower(tx.From),
			To:          strings.ToLower(tx.To),
			ValueWei:    tx.Value,
			TokenSymbol: tx.TokenSymbol,
			TokenName:   tx.TokenName,
			Contract:    strings.ToLower(tx.ContractAddress),
			BlockNumber: parseUint(tx.BlockNumber),
			Timestamp:   domain.ParseUnixSeconds(tx.TimeStamp),
			Direction:   direction(wallet, tx.From, tx.To),
			Kind:        "token",
		})
	}

	return transactions, nil
}

func (p *EtherscanProvider) get(ctx context.Context, values url.Values, target any) error {
	endpoint, err := url.Parse(p.baseURL)
	if err != nil {
		return fmt.Errorf("parse provider url: %w", err)
	}
	endpoint.RawQuery = values.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return fmt.Errorf("build provider request: %w", err)
	}

	response, err := p.client.Do(request)
	if err != nil {
		return fmt.Errorf("call provider: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode > 299 {
		return fmt.Errorf("provider returned status %d", response.StatusCode)
	}

	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		return fmt.Errorf("decode provider response: %w", err)
	}

	return nil
}

type etherscanResponse[T any] struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Result  []T    `json:"result"`
}

type nativeTx struct {
	BlockNumber string `json:"blockNumber"`
	TimeStamp   string `json:"timeStamp"`
	Hash        string `json:"hash"`
	From        string `json:"from"`
	To          string `json:"to"`
	Value       string `json:"value"`
}

type tokenTx struct {
	BlockNumber     string `json:"blockNumber"`
	TimeStamp       string `json:"timeStamp"`
	Hash            string `json:"hash"`
	From            string `json:"from"`
	To              string `json:"to"`
	Value           string `json:"value"`
	ContractAddress string `json:"contractAddress"`
	TokenName       string `json:"tokenName"`
	TokenSymbol     string `json:"tokenSymbol"`
}

func direction(wallet string, from string, to string) string {
	normalizedWallet := strings.ToLower(wallet)
	switch {
	case strings.ToLower(from) == normalizedWallet:
		return "out"
	case strings.ToLower(to) == normalizedWallet:
		return "in"
	default:
		return "unknown"
	}
}

func parseUint(value string) uint64 {
	parsed, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0
	}
	return parsed
}
