GO ?= go
BINARY := bin/zhy-api

.PHONY: build test vet run build-linux

build:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "-s -w" -o $(BINARY) ./cmd/server

build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -trimpath -ldflags "-s -w" -o $(BINARY)-linux-amd64 ./cmd/server

test:
	CGO_ENABLED=0 $(GO) test ./...

vet:
	CGO_ENABLED=0 $(GO) vet ./...

run:
	$(GO) run ./cmd/server -config config.json
