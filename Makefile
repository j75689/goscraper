.PHONY: all build run test test-coverage lint clean tidy

APP_NAME = goscraper
MAIN_FILE = cmd/goscraper/main.go
CONFIG_FILE = tests/config.yaml

all: tidy lint test build

build:
	@echo "=> Building $(APP_NAME)..."
	go build -o $(APP_NAME) $(MAIN_FILE)

run:
	@echo "=> Running $(APP_NAME) with default config..."
	go run $(MAIN_FILE) --config $(CONFIG_FILE) -v

test:
	@echo "=> Running tests..."
	go test ./... -v -cover

test-coverage:
	@echo "=> Running tests with global coverage..."
	go test ./... -coverpkg=./... -coverprofile=coverage.out
	go tool cover -func=coverage.out

lint:
	@echo "=> Running golangci-lint..."
	golangci-lint run ./...

clean:
	@echo "=> Cleaning up..."
	go clean
	rm -f $(APP_NAME)
	rm -f coverage.out
	rm -f *.json *.yaml

tidy:
	@echo "=> Tidying go modules..."
	go mod tidy
