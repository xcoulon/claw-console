# Stage 1: Build UI
FROM --platform=${BUILDPLATFORM} node:20-alpine AS ui-builder

WORKDIR /app/ui

# Copy package files
COPY ui/package*.json ./

# Install dependencies
RUN npm ci

# Copy UI source
COPY ui/ ./

# Build UI
RUN npm run build

# Stage 2: Build Go server
FROM --platform=${BUILDPLATFORM} mirror.gcr.io/library/golang:1.25 AS server-builder
ARG TARGETOS
ARG TARGETARCH

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY cmd/ ./cmd/
COPY internal/ ./internal/

# Build server binary
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} go build -o bin/claw-console ./cmd

# Stage 3: Runtime
FROM --platform=${TARGETPLATFORM} alpine:latest

WORKDIR /app

# Copy server binary from builder
COPY --from=server-builder /app/bin/claw-console /app/claw-console

# Copy UI static files from UI builder
COPY --from=ui-builder /app/ui/dist /app/ui/dist

USER 1000:1000

# Expose port
EXPOSE 8080

# Run server
ENTRYPOINT ["/app/claw-console", "serve"]
