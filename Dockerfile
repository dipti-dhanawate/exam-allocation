# ─── Build Stage ───────────────────────────────────────────
FROM golang:1.24-alpine AS builder

WORKDIR /app

ENV GOTOOLCHAIN=auto

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN go build -o main ./cmd

# ─── Run Stage ─────────────────────────────────────────────
FROM alpine:latest

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/main .

# Copy env file
COPY .env .

EXPOSE 8080

CMD ["./main"]