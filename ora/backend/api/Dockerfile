# ─── ORA Go API Gateway Dockerfile ───────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /build
COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/api-gateway ./cmd/server

# ─── Final minimal image ──────────────────────────────────────
FROM gcr.io/distroless/static-debian12 AS runtime

COPY --from=builder /bin/api-gateway /api-gateway

EXPOSE 8080
ENTRYPOINT ["/api-gateway"]
