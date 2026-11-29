# Format Go code
fmt:
    golangci-lint fmt

# Check Go formatting
fmt-check:
    golangci-lint fmt --diff

# Lint Go code
lint:
    golangci-lint run

# Run Go tests
test:
    go test ./...

# Run Go tests only for the code examples
test-examples:
    go test -tags=examples -run TestExamples ./internal/integration

# Run Go tests with coverage report (excluding generated sqlc files)
coverage:
    #!/usr/bin/env bash
    set -eo pipefail
    go test -coverprofile=coverage.out ./...
    grep -v -E "internal/store/(db|models|.*\.sql)\.go" coverage.out > coverage_clean.out
    mv coverage_clean.out coverage.out
    go tool cover -func=coverage.out

# Run Go development server
dev:
    go run ./cmd/wwb
