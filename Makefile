# CIBP Makefile

.PHONY: all build test clean install bench examples tools docs

# Build configuration
BINARY_DIR = bin
GO_BUILD_FLAGS = -v
GO_TEST_FLAGS = -v

# Default target
all: build test

# Build all components
build:
	@echo "🔨 Building CIBP..."
	@mkdir -p $(BINARY_DIR)
	go build $(GO_BUILD_FLAGS) ./pkg/cibp
	go build $(GO_BUILD_FLAGS) -o $(BINARY_DIR)/cibpctl ./cmd/cibpctl
	go build $(GO_BUILD_FLAGS) -o $(BINARY_DIR)/cibp-gen ./cmd/cibp-gen
	go build $(GO_BUILD_FLAGS) -o $(BINARY_DIR)/demo ./examples/go
	@echo "✅ Build completed"

# Run tests
test:
	@echo "🧪 Running tests..."
	go test $(GO_TEST_FLAGS) ./pkg/cibp
	go test $(GO_TEST_FLAGS) ./internal/...
	@echo "✅ Tests completed"

# Run benchmarks
bench:
	@echo "📊 Running benchmarks..."
	go test -bench=. -benchmem ./pkg/cibp
	@echo "✅ Benchmarks completed"

# Generate test coverage
coverage:
	@echo "📈 Generating test coverage..."
	go test -coverprofile=coverage.out ./pkg/cibp
	go tool cover -html=coverage.out -o coverage.html
	@echo "📄 Coverage report: coverage.html"

# Install tools
install:
	go install ./cmd/cibpctl
	go install ./cmd/cibp-gen
	@echo "✅ Tools installed"

# Build examples
examples:
	@echo "💡 Building examples..."
	go build -o $(BINARY_DIR)/demo ./examples/go
	@echo "✅ Examples built"

# Build tools
tools:
	@echo "🛠️ Building tools..."
	go build -o $(BINARY_DIR)/cibpctl ./cmd/cibpctl
	go build -o $(BINARY_DIR)/cibp-gen ./cmd/cibp-gen
	@echo "✅ Tools built"

# Generate documentation
docs:
	@echo "📚 Generating documentation..."
	go doc -all ./pkg/cibp > docs/api/go-api.txt
	@echo "✅ Documentation generated"

# Clean build artifacts
clean:
	@echo "🧹 Cleaning..."
	rm -rf $(BINARY_DIR)
	rm -f coverage.out coverage.html
	go clean ./...
	@echo "✅ Clean completed"

# Development setup
dev-setup:
	@echo "🔧 Setting up development environment..."
	go mod tidy
	go mod download
	@echo "✅ Development environment ready"

# Run demo
demo: build
	@echo "🚀 Running CIBP demo..."
	./$(BINARY_DIR)/demo

# Lint code
lint:
	@echo "🔍 Linting code..."
	go vet ./...
	go fmt ./...
	@echo "✅ Linting completed"

# Full CI pipeline
ci: lint test coverage bench
	@echo "✅ CI pipeline completed"

# Release build
release: clean
	@echo "🚀 Building release..."
	GOOS=windows GOARCH=amd64 go build -o $(BINARY_DIR)/windows/cibpctl.exe ./cmd/cibpctl
	GOOS=windows GOARCH=amd64 go build -o $(BINARY_DIR)/windows/cibp-gen.exe ./cmd/cibp-gen
	GOOS=linux GOARCH=amd64 go build -o $(BINARY_DIR)/linux/cibpctl ./cmd/cibpctl
	GOOS=linux GOARCH=amd64 go build -o $(BINARY_DIR)/linux/cibp-gen ./cmd/cibp-gen
	GOOS=darwin GOARCH=amd64 go build -o $(BINARY_DIR)/macos/cibpctl ./cmd/cibpctl
	GOOS=darwin GOARCH=amd64 go build -o $(BINARY_DIR)/macos/cibp-gen ./cmd/cibp-gen
	@echo "✅ Release build completed"