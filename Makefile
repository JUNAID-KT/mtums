BINARY := bin/api

.PHONY: build run test test-unit test-integration lint tidy

build:
	go build -o $(BINARY) ./cmd/api

run:
	go run ./cmd/api

test:
	go test ./... -race -count=1

test-unit:
	go test ./... -short -count=1

test-integration:
	go test ./... -run Integration -count=1

lint:
	go vet ./...

tidy:
	go mod tidy
