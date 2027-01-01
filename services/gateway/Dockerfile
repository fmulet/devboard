FROM golang:1.27.5-alpine AS builder

WORKDIR /src

COPY go.mod ./

COPY . .

RUN CGO_ENABLED=0 \
    GOOS=linux \
    go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/gateway \
    ./cmd/api


FROM alpine:3.25.1

RUN apk add --no-cache \
    ca-certificates \
    curl \
    && addgroup -S app \
    && adduser -S app -G app

WORKDIR /app

COPY --from=builder \
    /out/gateway \
    /app/gateway

USER app

ENTRYPOINT ["/app/gateway"]
