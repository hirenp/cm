.PHONY: build run clean install deps tidy

BINARY_NAME=cm
BUILD_DIR=bin

# Build the binary
build: deps
	go build -o $(BUILD_DIR)/$(BINARY_NAME) .

# Run the application
run: build
	./$(BUILD_DIR)/$(BINARY_NAME)

# Install dependencies
deps:
	go mod tidy
	go mod download

# Tidy dependencies
tidy:
	go mod tidy

# Clean build artifacts
clean:
	rm -rf $(BUILD_DIR)

# Install to GOPATH/bin
install: build
	cp $(BUILD_DIR)/$(BINARY_NAME) $(GOPATH)/bin/$(BINARY_NAME)

# Install to /usr/local/bin (requires sudo)
install-global: build
	sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/$(BINARY_NAME)

# Development: build and run
dev: build
	./$(BUILD_DIR)/$(BINARY_NAME)

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	golangci-lint run

# Run tests
test:
	go test ./...

# All checks
check: fmt lint test
