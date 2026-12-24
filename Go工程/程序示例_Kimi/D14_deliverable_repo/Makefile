.PHONY: build test lint

build:
	go build -o bin/taskctl ./cmd/taskctl

test:
	go test ./...

lint:
	golangci-lint run --config .golangci.yml ./...
