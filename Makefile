.PHONY: run test fmt build

run:
	go run ./cmd/indexer

test:
	go test ./...

fmt:
	go fmt ./...

build:
	go build -o bin/indexer ./cmd/indexer
