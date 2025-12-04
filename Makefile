.PHONY: build run dev clean swagger docker-up docker-down test

# Build the application
build:
	go build -o bin/api.exe ./cmd/api

# Run the application
run: build
	./bin/api.exe

# Run with hot reload (requires air)
dev:
	air

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf tmp/

# Generate swagger docs
swagger:
	swag init -g cmd/api/main.go -o docs

# Format swagger comments
swagger-fmt:
	swag fmt

# Docker commands
docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-build:
	docker-compose build

# Run tests
test:
	go test -v ./...

# Download dependencies
deps:
	go mod download
	go mod tidy

# Install dev tools
tools:
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/air-verse/air@latest
