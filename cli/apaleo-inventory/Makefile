.PHONY: build test lint install clean

build:
	go build -o bin/apaleo-inventory-pp-cli ./cmd/apaleo-inventory-pp-cli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/apaleo-inventory-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/apaleo-inventory-pp-mcp ./cmd/apaleo-inventory-pp-mcp

install-mcp:
	go install ./cmd/apaleo-inventory-pp-mcp

build-all: build build-mcp
