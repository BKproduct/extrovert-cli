.PHONY: build test lint install clean

build:
	go build -o bin/extrovert-pp-cli ./cmd/extrovert-pp-cli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/extrovert-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/extrovert-pp-mcp ./cmd/extrovert-pp-mcp

install-mcp:
	go install ./cmd/extrovert-pp-mcp

build-all: build build-mcp
