# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS builder
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o /app/bin/discord-bot ./cmd/bot

FROM alpine:3.21
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata && \
    adduser -D -u 10001 botuser

COPY --from=builder /app/bin/discord-bot /app/discord-bot

USER botuser
ENV APP_ENV=production
ENV LOG_LEVEL=info

ENTRYPOINT ["/app/discord-bot"]
