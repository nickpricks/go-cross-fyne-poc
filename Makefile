.PHONY: help tidy run build build-prod vet test clean-test clean clean-mod check-updates update-deps

# Default target
all: help

help:
	@echo "Available commands:"
	@echo "  make help          - Show this help message"
	@echo "  make tidy          - Run go mod tidy"
	@echo "  make run           - Run the application (go run main.go)"
	@echo "  make build         - Build the Windows binary (debug info included)"
	@echo "  make build-prod    - Build the optimized Windows binary (stripped symbols)"
	@echo "  make vet           - Run go vet static analysis"
	@echo "  make test          - Run unit tests"
	@echo "  make clean-test    - Clean the test cache"
	@echo "  make clean         - Remove build artifacts"
	@echo "  make clean-mod     - Clean the Go module cache"
	@echo "  make check-updates - Check for available dependency updates"
	@echo "  make update-deps   - Update all dependencies to latest versions"

tidy:
	go mod tidy

run:
	go run src/main.go

build:
	if not exist build mkdir build
	go build -o build/go-cross.exe ./src

build-prod:
	if not exist build mkdir build
	go build -ldflags="-s -w" -o build/go-cross-prod.exe ./src

vet:
	go vet ./...

test:
	go test ./...

clean-test:
	go clean -testcache

clean:
	if exist build rmdir /s /q build

clean-mod:
	go clean -modcache

check-updates:
	go list -u -m all

update-deps:
	go get -u ./...
	go mod tidy
