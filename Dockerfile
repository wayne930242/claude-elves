# Build stage
FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /build

# Copy go mod files
COPY go.mod go.sum* ./
RUN go mod download

# Copy source
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /build/claude-elves ./cmd/server

# Runtime stage
FROM node:20-slim

# Install system dependencies
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    git \
    curl \
    ssh \
    && rm -rf /var/lib/apt/lists/*

# Install Claude Code CLI
RUN npm install -g @anthropic-ai/claude-code

# Create non-root user
RUN useradd -m -s /bin/bash claude

# Create directories
RUN mkdir -p /app /workspace /data /home/claude/.claude && \
    chown -R claude:claude /app /workspace /data /home/claude

# Copy binary from builder
COPY --from=builder /build/claude-elves /app/claude-elves

# Copy scripts
COPY --chown=claude:claude scripts/ /app/scripts/

WORKDIR /app

USER claude

# Environment defaults
ENV PORT=8080 \
    ENVIRONMENT=production \
    CLAUDE_BIN=claude \
    CLAUDE_WORKSPACE=/workspace \
    CLAUDE_CONFIG_PATH=/home/claude/.claude \
    AUTH_MODE=oauth \
    ENABLE_SSE=true \
    ENABLE_WEBHOOK=true \
    ENABLE_MCP=true \
    RESPONSE_HANDLER=default

EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

ENTRYPOINT ["/app/claude-elves"]
