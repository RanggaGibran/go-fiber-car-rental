# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Install git for go mod download
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/api

# Production stage
FROM alpine:latest

WORKDIR /app

# Install ca-certificates and tzdata for HTTPS and timezone support
RUN apk --no-cache add ca-certificates tzdata

# Copy binary from builder
COPY --from=builder /app/main .

# Copy .env.example as .env (will be overridden by docker-compose environment)
COPY --from=builder /app/.env.example .env

# Create uploads directory
RUN mkdir -p uploads/cars uploads/renters

# Expose port
EXPOSE 3000

# Run the application
CMD ["./main"]
