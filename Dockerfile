# ============================================================================
# NEPHRO-DETECT Dockerfile
# Multi-stage build for minimal production image
# ============================================================================

# Stage 1: Build
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go mod files first (for better caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application with optimizations
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.Version=1.0.0 -X main.BuildTime=$(date -u +%Y%m%d.%H%M%S)" \
    -o nephro-detect \
    ./cmd/api

# Stage 2: Production (minimal image)
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata

# Create non-root user for security
RUN addgroup -g 1000 nephro && \
    adduser -D -u 1000 -G nephro nephro

# Set working directory
WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/nephro-detect .
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/configs ./configs

# Copy migrations script
COPY --from=builder /app/nephro-detect .

# Set ownership to non-root user
RUN chown -R nephro:nephro /root/

# Switch to non-root user
USER nephro

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/api/v1/health || exit 1

# Set environment variables
ENV GIN_MODE=release
ENV ENVIRONMENT=production

# Entry point
ENTRYPOINT ["./nephro-detect"]
