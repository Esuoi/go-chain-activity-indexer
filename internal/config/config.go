package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Addr          string
	DataPath      string
	EtherscanKey  string
	EtherscanURL  string
	RequestTimeout time.Duration
}

func FromEnv() Config {
	timeoutSeconds := intFromEnv("REQUEST_TIMEOUT_SECONDS", 12)

	return Config{
		Addr:           stringFromEnv("HTTP_ADDR", ":8080"),
		DataPath:       stringFromEnv("DATA_PATH", "data/transactions.jsonl"),
		EtherscanKey:   os.Getenv("ETHERSCAN_API_KEY"),
		EtherscanURL:   stringFromEnv("ETHERSCAN_BASE_URL", "https://api.etherscan.io/api"),
		RequestTimeout: time.Duration(timeoutSeconds) * time.Second,
	}
}

func stringFromEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func intFromEnv(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
