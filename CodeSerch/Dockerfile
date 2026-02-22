# ─── Build Stage ───────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git make

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags "-s -w" \
    -o /bin/codesearch ./cmd/codesearch

# ─── Runtime Stage ─────────────────────────────────────────────
FROM alpine:3.19

RUN apk add --no-cache ca-certificates

COPY --from=builder /bin/codesearch /usr/local/bin/codesearch

WORKDIR /data
ENTRYPOINT ["codesearch"]
CMD ["--help"]
