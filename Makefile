.PHONY: run build tidy lint test clean help

APP_NAME=hr-system
BINARY=bin/$(APP_NAME)
MAIN=cmd/api/main.go

## run: Jalankan aplikasi (dengan hot reload jika air tersedia)
run:
	@if command -v air > /dev/null; then \
		air; \
	else \
		go run $(MAIN); \
	fi

## build: Build binary ke folder bin/
build:
	@mkdir -p bin
	go build -o $(BINARY) $(MAIN)

## tidy: Bersihkan dan update go.mod dan go.sum
tidy:
	go mod tidy

## lint: Jalankan golangci-lint
lint:
	golangci-lint run ./...

## test: Jalankan semua unit test
test:
	go test ./... -v -count=1

## clean: Hapus binary dan cache build
clean:
	rm -rf bin/
	go clean -testcache

## help: Tampilkan daftar command
help:
	@grep -E '^##' Makefile | sed 's/## //'
