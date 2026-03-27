# ── Build stage ────────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /transactions-api ./cmd/api

# ── Runtime stage ───────────────────────────────────────────────────────────
FROM scratch

COPY --from=builder /transactions-api /transactions-api

EXPOSE 8080

ENTRYPOINT ["/transactions-api"]
