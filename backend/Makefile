.PHONY: help build run test test-integration clean fmt lint

help:
	@echo "Available targets:"
	@echo "  build       Build the application"
	@echo "  run         Run the application"
	@echo "  test        Run tests"
	@echo "  test-integration Run integration tests"
	@echo "  clean       Clean build artifacts"
	@echo "  fmt         Format code"
	@echo "  lint        Run linter"
	@echo "  deps        Download dependencies"

build:
	CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o codeweave-server ./cmd/server

run:
	go run ./cmd/server

test:
	go test -v -cover ./...

test-integration:
	RUN_INTEGRATION_TESTS=1 go test -v ./integration

clean:
	rm -f codeweave-server

fmt:
	go fmt ./...

lint:
	golangci-lint run ./...

deps:
	go mod download
	go mod tidy

dev:
	go run ./cmd/server

.PHONY: docker-build docker-run docker-clean
docker-build:
	docker build -t codeweave-backend -f Dockerfile .

docker-run:
	docker run -p 8080:8080 codeweave-backend

docker-clean:
	docker rmi codeweave-backend
