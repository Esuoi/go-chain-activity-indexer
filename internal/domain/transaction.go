package domain

import (
	"strconv"
	"time"
)

type Transaction struct {
	Hash        string    `json:"hash"`
	Chain       string    `json:"chain"`
	Wallet      string    `json:"wallet"`
	From        string    `json:"from"`
	To          string    `json:"to"`
	ValueWei    string    `json:"valueWei"`
	TokenSymbol string    `json:"tokenSymbol,omitempty"`
	TokenName   string    `json:"tokenName,omitempty"`
	Contract    string    `json:"contract,omitempty"`
	BlockNumber uint64    `json:"blockNumber"`
	Timestamp   time.Time `json:"timestamp"`
	Direction   string    `json:"direction"`
	Kind        string    `json:"kind"`
}

type WalletSummary struct {
	Wallet         string    `json:"wallet"`
	Chain          string    `json:"chain"`
	Total          int       `json:"total"`
	Incoming       int       `json:"incoming"`
	Outgoing       int       `json:"outgoing"`
	NativeTransfers int      `json:"nativeTransfers"`
	TokenTransfers  int      `json:"tokenTransfers"`
	LastSeenAt      time.Time `json:"lastSeenAt,omitempty"`
}

func ParseUnixSeconds(value string) time.Time {
	seconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return time.Time{}
	}
	return time.Unix(seconds, 0).UTC()
}
