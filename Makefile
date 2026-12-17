# Makefile
BINARY_NAME := zupfmanager
GIT_VERSION := $(shell git describe --tags --always --dirty)
VERSION := $(GIT_VERSION) $(shell date '+%Y-%m-%d %H:%M:%S')
COMMIT := $(shell git rev-parse HEAD)
MODULE := $(shell grep "^module " go.mod | awk '{print $$2}')
GO_LDFLAGS := -X '$(MODULE)/cmd.Version=$(VERSION)' -X '$(MODULE)/cmd.GitCommit=$(COMMIT)'

# Help target
help:
	@echo "$(BINARY_NAME) - Makefile targets:"
	@echo ""
	@echo "Building:"
	@echo "  make all                  - Build $(BINARY_NAME) with embedded frontend (default)"
	@echo "  make build                - Same as 'all'"
	@echo "  make build-embedded       - Build with embedded frontend"
	@echo "  make build-external       - Build with external frontend files"
	@echo "  make build-backend        - Build backend only (no frontend)"
	@echo "  make build-linux          - Build for Linux (amd64)"
	@echo "  make build-macos-amd64    - Build for macOS Intel"
	@echo "  make build-macos-arm64    - Build for macOS Apple Silicon"
	@echo "  make build-macos          - Build for both macOS architectures"
	@echo "  make build-windows        - Build for Windows"
	@echo "  make build-all            - Build for macOS and Windows"
	@echo ""
	@echo "Frontend:"
	@echo "  make frontend             - Build frontend"
	@echo "  make frontend-deps        - Install frontend dependencies"
	@echo "  make frontend-copy        - Copy frontend to dist/"
	@echo "  make frontend-embed       - Prepare frontend for embedding"
	@echo ""
	@echo "Packaging:"
	@echo "  make package-linux        - Package Linux build"
	@echo "  make package-macos-amd64  - Package macOS Intel build"
	@echo "  make package-macos-arm64  - Package macOS Apple Silicon build"
	@echo "  make package-windows      - Package Windows build"
	@echo "  make package-all          - Package all platforms"
	@echo ""
	@echo "Testing:"
	@echo "  make test                 - Run all tests"
	@echo "  make test-coverage        - Run tests with coverage report"
	@echo "  make test-integration     - Run integration tests"
	@echo "  make test-race            - Run tests with race detection"
	@echo "  make test-bench           - Run benchmarks"
	@echo ""
	@echo "Development:"
	@echo "  make dev                  - Start backend API server only"
	@echo "  make dev-hot              - Start with hot reload (frontend + backend)"
	@echo "  make completion           - Build shell completions"
	@echo "  make clean                - Clean build artifacts"
	@echo "  make help                 - Show this help message"

# Standardziel
all: build-embedded

# Frontend build
frontend:
	@echo "Building frontend..."
	@cd frontend && \
		if [ -f package-lock.json ]; then \
			npm ci; \
		else \
			npm install; \
		fi && \
		npm run build
	@echo "Frontend build complete: frontend/dist/"

# Frontend development dependencies
frontend-deps:
	@echo "Installing frontend dependencies..."
	@cd frontend && npm install
	@echo "Frontend dependencies installed."

# Copy frontend to dist (useful after manual frontend builds)
frontend-copy:
	@echo "Copying frontend to dist/frontend..."
	@mkdir -p dist
	@rm -rf dist/frontend
	@cp -r frontend/dist dist/frontend
	@echo "Frontend copied to dist/frontend/"

# install completions
completion:
	@echo "building completions"	
	@zupfmanager completion > ~/.zsh/completions/_zupfmanager
	@echo please execute 'source ~/.zshrc to activate the completions'

# Build für aktuelles System (embedded frontend)
build: build-embedded

# Build with external frontend files (legacy)
build-external: frontend
	@echo "Building $(BINARY_NAME) with external frontend für $(shell go env GOOS)/$(shell go env GOARCH)..."
	@mkdir -p dist
	@go build -ldflags "$(GO_LDFLAGS)" -o dist/$(BINARY_NAME)-external
	@rm -rf pkg/api/frontend/
	@echo "Copying frontend to dist/frontend..."
	@rm -rf dist/frontend
	@cp -r frontend/dist dist/frontend
	@echo "External build complete: dist/$(BINARY_NAME)-external $(VERSION) $(COMMIT)"
	@echo "Frontend included: dist/frontend/"
# Build nur Backend (ohne Frontend)
build-backend:
	@echo "Building $(BINARY_NAME) backend only für $(shell go env GOOS)/$(shell go env GOARCH)..."
	@mkdir -p dist
	@go build -ldflags "$(GO_LDFLAGS)" -o dist/$(BINARY_NAME)
	@rm -rf pkg/api/frontend/
	@echo "Backend build abgeschlossen: dist/$(BINARY_NAME) $(VERSION) $(COMMIT)"

# Build for Linux (amd64) with frontend
build-linux: frontend
	@echo "Building $(BINARY_NAME) for linux/amd64..."
	@mkdir -p dist
	@GOOS=linux GOARCH=amd64 CGO_ENABLED=1 go build -ldflags "$(GO_LDFLAGS)" -o dist/$(BINARY_NAME)-linux-amd64
	@rm -rf pkg/api/frontend/
	@rm -rf dist/frontend-linux
	@cp -r frontend/dist dist/frontend-linux
	@echo "Build complete: dist/$(BINARY_NAME)-linux-amd64 with frontend"

# Build for macOS (amd64) with frontend
build-macos-amd64: frontend
	@echo "Building $(BINARY_NAME) for darwin/amd64..."
	@mkdir -p dist
	@GOOS=darwin GOARCH=amd64 CGO_ENABLED=1 go build -ldflags "$(GO_LDFLAGS)" -o dist/$(BINARY_NAME)-darwin-amd64
	@rm -rf pkg/api/frontend/
	@rm -rf dist/frontend-darwin-amd64
	@cp -r frontend/dist dist/frontend-darwin-amd64
	@echo "Build complete: dist/$(BINARY_NAME)-darwin-amd64 with frontend"

# Build for macOS (arm64 - Apple Silicon) with frontend
build-macos-arm64: frontend
	@echo "Building $(BINARY_NAME) for darwin/arm64..."
	@mkdir -p dist
	@GOOS=darwin GOARCH=arm64 CGO_ENABLED=1 go build -ldflags "$(GO_LDFLAGS)" -o dist/$(BINARY_NAME)-darwin-arm64
	@rm -rf pkg/api/frontend/
	@rm -rf dist/frontend-darwin-arm64
	@cp -r frontend/dist dist/frontend-darwin-arm64
	@echo "Build complete: dist/$(BINARY_NAME)-darwin-arm64 with frontend"

# Build for Windows with frontend
build-windows: frontend
	@echo "Building $(BINARY_NAME) for windows/amd64..."
	@mkdir -p dist
	@GOOS=windows GOARCH=amd64 CGO_ENABLED=1 go build -ldflags "$(GO_LDFLAGS)" -o dist/$(BINARY_NAME)-windows-amd64.exe
	@rm -rf pkg/api/frontend/
	@rm -rf dist/frontend-windows
	@cp -r frontend/dist dist/frontend-windows
	@echo "Build complete: dist/$(BINARY_NAME)-windows-amd64.exe with frontend"

# Build for both macOS architectures
build-macos: build-macos-amd64 build-macos-arm64

# Build for both macOS and Windows
build-all: build-embedded-macos build-windows

# Create release packages
package-linux: build-linux
	@echo "Creating Linux package..."
	@cd dist && tar -czf $(BINARY_NAME)-linux-amd64.tar.gz $(BINARY_NAME)-linux-amd64 frontend-linux/
	@echo "Linux package created: dist/$(BINARY_NAME)-linux-amd64.tar.gz"

package-macos-amd64: build-macos-amd64
	@echo "Creating macOS Intel package..."
	@cd dist && tar -czf $(BINARY_NAME)-darwin-amd64.tar.gz $(BINARY_NAME)-darwin-amd64 frontend-darwin-amd64/
	@echo "macOS Intel package created: dist/$(BINARY_NAME)-darwin-amd64.tar.gz"

package-macos-arm64: build-macos-arm64
	@echo "Creating macOS Apple Silicon package..."
	@cd dist && tar -czf $(BINARY_NAME)-darwin-arm64.tar.gz $(BINARY_NAME)-darwin-arm64 frontend-darwin-arm64/
	@echo "macOS Apple Silicon package created: dist/$(BINARY_NAME)-darwin-arm64.tar.gz"

package-windows: build-windows
	@echo "Creating Windows package..."
	@cd dist && zip -r $(BINARY_NAME)-windows-amd64.zip $(BINARY_NAME)-windows-amd64.exe frontend-windows/
	@echo "Windows package created: dist/$(BINARY_NAME)-windows-amd64.zip"

# Package all platforms
package-all: package-linux package-macos-amd64 package-macos-arm64 package-windows

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf dist/
	@rm -rf frontend/dist/
	@rm -rf pkg/api/frontend/
	@echo "Clean complete."

# Development server (backend only)
dev:
	@echo "Starting development server (backend)..."
	@go run . api --port 8080

# Development server with hot reload (frontend + backend)
dev-hot:
	@echo "Starting development environment with hot reload..."
	@echo "Frontend: http://localhost:5173 (Vite dev server with hot reload)"
	@echo "Backend API: http://localhost:8080"
	@echo "Health check: http://localhost:8080/api/health"
	@echo ""
	@echo "Starting backend and frontend..."
	@trap 'kill %1 %2' EXIT; \
	go run . api --port 8080 & \
	cd frontend && npm run dev

# Testing targets
test:
	@echo "Running all tests..."
	@go test -v ./...

test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -cover ./...
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-integration: build
	@echo "Running integration tests..."
	@go test -v -tags=integration ./...

test-race:
	@echo "Running tests with race detection..."
	@go test -v -race ./...

test-bench:
	@echo "Running benchmarks..."
	@go test -v -bench=. ./...

# Phony targets
.PHONY: all build build-external build-backend frontend frontend-deps frontend-copy frontend-embed build-embedded build-linux build-macos-amd64 build-macos-arm64 build-macos build-windows build-all package-linux package-macos-amd64 package-macos-arm64 package-windows package-all clean dev dev-hot completion test test-coverage test-integration test-race test-bench help

# Prepare frontend for embedding
frontend-embed: frontend
	@echo "Preparing frontend for embedding..."
	@rm -rf pkg/api/frontend/dist
	@mkdir -p pkg/api/frontend
	@cp -r frontend/dist pkg/api/frontend/
	@echo "Frontend prepared for embedding: pkg/api/frontend/dist/"

# Build with embedded frontend (single executable)
build-embedded: frontend-embed
	@echo "Building $(BINARY_NAME) with embedded frontend für $(shell go env GOOS)/$(shell go env GOARCH)..."
	@mkdir -p dist
	@go build -tags embed_frontend -ldflags "$(GO_LDFLAGS)" -o dist/$(BINARY_NAME)
	@rm -rf pkg/api/frontend/
	@echo "Embedded build complete: dist/$(BINARY_NAME) $(VERSION) $(COMMIT)"
	@echo "Frontend is embedded in the executable"

