# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/sso ./cmd/server

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/sso .

# Copy migrations
COPY --from=builder /app/internal/infrastructure/persistence/sqlserver/migrations /app/migrations

# Create migrations directory if it doesn't exist
RUN mkdir -p /app/migrations

# Expose port
EXPOSE 8080

# Run the application
CMD ["./sso"]

