.PHONY: run test fmt build web-dev web-build

run:
	go run ./cmd/indexer

test:
	go test ./...

fmt:
	go fmt ./...

build:
	go build -o bin/indexer ./cmd/indexer

web-dev:
	cd web && npm run dev

web-build:
	cd web && npm run build
