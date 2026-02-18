.PHONY: run test lint build

run:
	go run cmd/api/main.go

test:
	go test -race -coverprofile=coverage.out ./...

lint:
	golangci-lint run ./...

build:
	CGO_ENABLED=0 go build -ldflags="-w -s" -o bin/api cmd/api/main.go
