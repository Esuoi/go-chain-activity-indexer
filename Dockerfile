FROM golang:1.22-alpine AS build

WORKDIR /src
COPY go.mod ./
COPY . .
RUN go build -o /out/indexer ./cmd/indexer

FROM alpine:3.20

WORKDIR /app
COPY --from=build /out/indexer /app/indexer

ENV HTTP_ADDR=:8080
ENV DATA_PATH=/app/data/transactions.jsonl

EXPOSE 8080
CMD ["/app/indexer"]
