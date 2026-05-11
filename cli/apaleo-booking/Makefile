.PHONY: build test lint install clean

build:
	go build -o bin/apaleo-booking-pp-cli ./cmd/apaleo-booking-pp-cli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/apaleo-booking-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/apaleo-booking-pp-mcp ./cmd/apaleo-booking-pp-mcp

install-mcp:
	go install ./cmd/apaleo-booking-pp-mcp

build-all: build build-mcp
