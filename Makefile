.PHONY: build test fmt verify ui ci

build:
	go build -o bin/nocaeb ./cmd/nocaeb

test:
	go test ./...

fmt:
	gofmt -w cmd internal

verify:
	go run ./cmd/nocaeb verify --runs 3 --allow-fail

ui:
	npm --prefix ui run build

ci: test
	go vet ./...
	go build ./cmd/nocaeb
