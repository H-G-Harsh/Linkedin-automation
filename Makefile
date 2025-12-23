.PHONY: build run clean test fmt vet deps setup

# Build the application
build:
	go build -o linkedin-bot ./cmd/app

# Run the application
run:
	go run ./cmd/app/main.go

# Clean build artifacts
clean:
	rm -f linkedin-bot linkedin-bot.exe
	rm -rf data/ logs/

# Run tests
test:
	go test -v ./...

# Format code
fmt:
	go fmt ./...

# Run go vet
vet:
	go vet ./...

# Download dependencies
deps:
	go mod download
	go mod tidy

# Setup project (create directories, copy env file)
setup:
	mkdir -p data logs
	cp .env.example .env
	@echo "Setup complete! Edit .env with your credentials."

# Run with race detector
run-race:
	go run -race ./cmd/app/main.go

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build -o linkedin-bot-linux-amd64 ./cmd/app
	GOOS=darwin GOARCH=amd64 go build -o linkedin-bot-darwin-amd64 ./cmd/app
	GOOS=windows GOARCH=amd64 go build -o linkedin-bot-windows-amd64.exe ./cmd/app

# Install development tools
install-tools:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run linter
lint:
	golangci-lint run

# Help
help:
	@echo "Available targets:"
	@echo "  build       - Build the application"
	@echo "  run         - Run the application"
	@echo "  clean       - Clean build artifacts and data"
	@echo "  test        - Run tests"
	@echo "  fmt         - Format code"
	@echo "  vet         - Run go vet"
	@echo "  deps        - Download dependencies"
	@echo "  setup       - Setup project directories and env file"
	@echo "  lint        - Run linter"
	@echo "  help        - Show this help message"
