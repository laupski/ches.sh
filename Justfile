# justfile for ches.sh - SSH Chess Server

# Binary name and paths
binary := "chesssh"
cmd := "cmd/server"

# Show available recipes
default:
    @just --list

# Build the server
build:
    go build -o bin/{{binary}} ./{{cmd}}

# Run the server directly
run:
    go run ./{{cmd}}

# Run tests
test:
    go test ./...

# Run tests with verbose output
test-v:
    go test -v ./...

# Run tests with coverage
test-cover:
    go test -coverprofile=coverage.out ./...
    go tool cover -html=coverage.out -o coverage.html

# Format code
fmt:
    go fmt ./...

# Tidy dependencies
tidy:
    go mod tidy

# Vet code for potential issues
vet:
    go vet ./...

# Run staticcheck if available
lint:
    @which staticcheck > /dev/null && staticcheck ./... || echo "staticcheck not installed, skipping"

# Run all checks (fmt, vet, test)
check: fmt vet test

# Clean build artifacts
clean:
    rm -rf bin/
    rm -f coverage.out coverage.html

# Build and run the server
dev: build
    ./bin/{{binary}}

# Generate SSH host key if not exists
keygen:
    @mkdir -p .ssh
    @test -f .ssh/id_ed25519 || ssh-keygen -t ed25519 -f .ssh/id_ed25519 -N ""

# Run the server (ensure keys exist first)
serve: keygen run

# Build a release binary with optimizations
release:
    CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/{{binary}} ./{{cmd}}

# Install the server to GOPATH/bin
install:
    go install ./{{cmd}}

# Connect to the local server for testing
connect:
    ssh -p 2222 localhost

# Watch for changes and rebuild (requires entr)
watch:
    @which entr > /dev/null || (echo "entr not installed. Install with: brew install entr" && exit 1)
    find . -name '*.go' | entr -r just run
