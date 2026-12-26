FROM golang:1.27.5-alpine AS builder

WORKDIR /src/services/workspace

COPY services/workspace/go.mod services/workspace/go.sum ./
COPY contracts/go.mod contracts/go.sum /src/contracts/

RUN go mod download \
    && go mod verify

COPY services/workspace/ .
COPY contracts /src/contracts

RUN CGO_ENABLED=0 \
    GOOS=linux \
    go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/service \
    ./cmd/api


FROM alpine:3.25.1

RUN apk add --no-cache \
    ca-certificates \
    curl \
    && addgroup -S app \
    && adduser -S app -G app

WORKDIR /app

COPY --from=builder \
    /out/service \
    /app/service

USER app

ENTRYPOINT ["/app/service"]
