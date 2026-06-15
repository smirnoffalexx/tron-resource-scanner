# syntax=docker/dockerfile:1

FROM golang:1.26.4-alpine AS builder

WORKDIR /app

RUN apk add --no-cache ca-certificates git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /server ./cmd/server

FROM alpine:latest

RUN apk add --no-cache ca-certificates \
    && adduser -D -H -u 65532 appuser

WORKDIR /app

COPY --from=builder /server /app/server

USER appuser

ENTRYPOINT ["/app/server"]
