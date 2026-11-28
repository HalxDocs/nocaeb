.PHONY: build test fmt

build:
	go build -o bin/nocaeb ./cmd/nocaeb

test:
	go test ./...

fmt:
	gofmt -w cmd internal
