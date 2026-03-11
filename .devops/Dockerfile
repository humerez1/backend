# Multi-stage build for Template Maker Backend
FROM golang:1.24.6-bookworm AS builder

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Try to generate docs, but don't fail if it doesn't work
RUN mkdir -p docs && \
    go install github.com/parvez3019/go-swagger3@latest && \
    go-swagger3 \
        --module-path . \
        --output docs/oas.json \
        --schema-without-pkg \
        --generate-yaml true \
        --yaml-output docs/oas.yaml || \
    (echo '{"info": {"title": "Template Maker API", "version": "1.0"}, "paths": {}}' > docs/oas.json && \
     echo 'info:\n  title: Template Maker API\n  version: "1.0"\npaths: {}' > docs/oas.yaml && \
     echo "⚠️ Generated placeholder docs")

# Build arguments
ARG VERSION=dev
ARG BUILD_TIME
ARG GO_VERSION=1.24.6

# Build the application
RUN CGO_ENABLED=1 go build \
    -ldflags="-X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME}" \
    -o tm-backend main.go

# Final runtime image
FROM debian:bookworm-slim

# Install WeasyPrint dependencies (according to official docs)
RUN apt-get update && apt-get install -y \
    ca-certificates \
    libffi-dev \
    libharfbuzz-subset0 \
    libharfbuzz0b \
    libjpeg-dev \
    libopenjp2-7-dev \
    libpango-1.0-0 \
    libpangoft2-1.0-0 \
    python3 \
    python3-pip \
    && rm -rf /var/lib/apt/lists/*

# Install WeasyPrint
RUN pip3 install --no-cache-dir --break-system-packages weasyprint==66.0

# Verify WeasyPrint
RUN python3 -c "import weasyprint; print('WeasyPrint OK')" && weasyprint --info

# Create user
RUN useradd --create-home --shell /bin/bash appuser

# Set working directory
WORKDIR /app
COPY --from=builder /app/tm-backend ./tm-backend
COPY --from=builder /app/docs ./docs/
COPY --from=builder /app/assets/imgs ./assets/imgs/
## Copy runtime template resources (HTML) and optional static assets
COPY --from=builder /app/templates ./templates
# If you need images/css/js served, uncomment the next line (directory exists in repo as assets/)
# COPY --from=builder /app/assets ./assets

RUN chmod +x tm-backend && chown -R appuser:appuser /app

# Switch to non-root user
USER appuser

# Expose port (adjust as needed)
EXPOSE 8080

# Run the application
CMD ["./tm-backend", "seed"]