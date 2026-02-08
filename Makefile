.PHONY: build generate lint test

build:
	go build -o bin/requind ./cmd/requind

generate:
	go generate ./...

lint:
	golangci-lint run

test:
	go test -v ./...

run:
	go run ./cmd/requind