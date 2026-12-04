.PHONY: build test lint install clean

build:
	go build -o bin/xcli ./cmd/xcli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/xcli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/xcli-mcp ./cmd/xcli-mcp

install-mcp:
	go install ./cmd/xcli-mcp

build-all: build build-mcp
