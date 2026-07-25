# syntax=docker/dockerfile:1

FROM golang:1.26.4-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o payment-service ./cmd/api

FROM alpine:3.20

RUN apk add --no-cache ca-certificates && \
    adduser -D -u 1000 appuser

WORKDIR /app

COPY --from=builder /app/payment-service .

USER appuser

EXPOSE 8080

ENTRYPOINT ["./payment-service"]
