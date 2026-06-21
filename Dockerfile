# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS builder
WORKDIR /src
RUN apk add --no-cache ca-certificates
COPY go.mod ./
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /shop-api ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates \
    && adduser -D -u 65532 appuser
WORKDIR /app
COPY --from=builder /shop-api /app/shop-api
USER 65532
EXPOSE 8080
ENTRYPOINT ["/app/shop-api"]
