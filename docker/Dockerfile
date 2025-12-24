# Build stage
FROM golang:1.22-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make

WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binaries
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o worker ./cmd/worker

# API stage
FROM alpine:latest AS api

RUN apk --no-cache add ca-certificates curl postgresql-client

WORKDIR /app

# Copy API binary and migrations
COPY --from=builder /build/api .
COPY --from=builder /build/migrations ./migrations

# Install migrate tool
RUN curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.0/migrate.linux-amd64.tar.gz | tar xvz && \
    mv migrate /usr/local/bin/migrate && \
    chmod +x /usr/local/bin/migrate

# Create entrypoint script
RUN echo '#!/bin/sh' > /app/entrypoint.sh && \
    echo 'echo "Running database migrations..."' >> /app/entrypoint.sh && \
    echo 'migrate -path /app/migrations -database "$DATABASE_URL" up' >> /app/entrypoint.sh && \
    echo 'echo "Starting API server..."' >> /app/entrypoint.sh && \
    echo 'exec /app/api' >> /app/entrypoint.sh && \
    chmod +x /app/entrypoint.sh

EXPOSE 8080

ENTRYPOINT ["/app/entrypoint.sh"]

# Worker stage
FROM alpine:latest AS worker

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy worker binary
COPY --from=builder /build/worker .

ENTRYPOINT ["/app/worker"]
