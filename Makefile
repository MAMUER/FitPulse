.PHONY: proto tidy fmt vet lint test check imports frontend-install frontend-lint frontend-test frontend-build coverage coverage-check build clean swag help pip-compile js-check
BIN_DIR := bin
GO_VERSION := 1.27.5

imports:
	@echo "Updating Go imports with gci..."
	@go install github.com/daixiang0/gci@v0.14.0
	@gci write -s standard -s default -s 'prefix(github.com/MAMUER/project)' --skip-generated --skip-vendor cmd internal || echo "gci failed, continuing without import reorganization"
	@echo "Imports step finished."

tidy:
	@echo "Tidying Go modules..."
	@go mod tidy
	@echo "Tidy complete."

fmt:
	@echo "Formatting Go code..."
	@go fmt ./...
	@echo "Format complete."

vet:
	@echo "Running go vet..."
	@go vet ./...
	@echo "Vet complete."

lint:
	@echo "Running golangci-lint..."
	@go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run --max-issues-per-linter=0 ./cmd/... ./internal/...
	@echo "Lint complete."

test:
	@echo "Running unit tests..."
	@go test -short -v -timeout 5m ./...
	@echo "Tests complete."

coverage:
	@echo "Generating Go coverage..."
	@mkdir -p $(BIN_DIR)
	@go test -short -covermode=atomic -coverprofile="$(BIN_DIR)/coverage.out" ./...
	@grep -v 'api/rest/docs.go' "$(BIN_DIR)/coverage.out" > "$(BIN_DIR)/coverage.out.tmp" && mv "$(BIN_DIR)/coverage.out.tmp" "$(BIN_DIR)/coverage.out"
	@echo "Coverage report generated at $(BIN_DIR)/coverage.out"
	@go tool cover -func=$(BIN_DIR)/coverage.out | tail -1

coverage-check: coverage
	@echo "Checking coverage threshold..."
	@bash scripts/ci/test/coverage-check.sh $(BIN_DIR)/coverage.out

build:
	@echo "Building Go binaries into $(BIN_DIR)/..."
	@mkdir -p $(BIN_DIR)
	@go build -o $(BIN_DIR)/gateway ./cmd/gateway
	@go build -o $(BIN_DIR)/user-service ./cmd/user-service
	@go build -o $(BIN_DIR)/training-service ./cmd/training-service
	@go build -o $(BIN_DIR)/biometric-service ./cmd/biometric-service
	@go build -o $(BIN_DIR)/classifier ./cmd/classifier
	@go build -o $(BIN_DIR)/device-aggregator ./cmd/device-aggregator
	@go build -o $(BIN_DIR)/data-processor ./cmd/data-processor
	@go build -o $(BIN_DIR)/admin-cli ./cmd/admin-cli
	@echo "Build complete. Binaries are in $(BIN_DIR)/"

clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BIN_DIR)
	@find . -maxdepth 1 -type f -name '*.test' -delete
	@echo "Clean complete."

check: tidy fmt vet lint test frontend-install frontend-build
	@echo "========================================"
	@echo "  ALL CHECKS PASSED!"
	@echo "========================================"

pip-compile:
	@echo "Compiling Python requirements..."
	@pip-compile cmd/gan-service/requirements.in --output-file cmd/gan-service/requirements.txt
	@echo "pip-compile complete."

js-check:
	@echo "Checking JavaScript syntax..."
	@node --check web/src/services/api.js
	@echo "JS syntax OK."

proto:
	@echo "Generating proto files..."
	@bash scripts/proto.sh

swag:
	@echo "Generating Swagger docs..."
	@go install github.com/swaggo/swag/cmd/swag@v1.16.6
	@swag init -g cmd/gateway/main.go -o api/rest --parseDependency --parseInternal

frontend-install:
	@echo "Installing frontend dependencies..."
	@npm --prefix web ci --legacy-peer-deps
	@echo "Frontend dependencies installed."

frontend-lint:
	@echo "Running frontend lint..."
	@npm --prefix web run lint
	@echo "Frontend lint complete."

frontend-test:
	@echo "Running frontend tests..."
	@npm --prefix web run test
	@echo "Frontend tests complete."

frontend-build:
	@echo "Building frontend..."
	@npm --prefix web run build
	@echo "Frontend build complete."

help:
	@echo "Available commands:"
	@echo "  make tidy            - Tidy Go modules"
	@echo "  make fmt             - Format Go code"
	@echo "  make vet             - Run go vet"
	@echo "  make lint            - Run golangci-lint"
	@echo "  make test            - Run unit tests"
	@echo "  make check           - Run tidy, fmt, vet, lint, coverage, frontend-install, frontend-build, pip-compile"
	@echo "  make build           - Build all Go binaries into bin/"
	@echo "  make clean           - Remove bin/ and stray .exe/.test files"
	@echo "  make proto           - Generate proto files"
	@echo "  make frontend-install - Install frontend dependencies with npm"
	@echo "  make imports         - Update Go imports with gci"
	@echo "  make pip-compile     - Compile Python requirements with pip-compile"
	@echo "  make coverage         - Generate Go coverage report in bin/coverage.out"
	@echo "  make js-check        - Check JavaScript syntax with Node.js"
	@echo "  make frontend-lint   - Lint frontend code with Biome"
	@echo "  make frontend-test   - Run frontend tests with Vitest"
	@echo "  make frontend-build  - Build frontend with Vite"
