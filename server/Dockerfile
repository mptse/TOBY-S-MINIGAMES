# Etapa 1: Compilacion del binario estatico en Go
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/seed-games ./cmd/seed-games

# Etapa 2: Imagen minima de ejecucion (sin compilador ni paquetes innecesarios)
FROM alpine:3.21

RUN apk --no-cache add ca-certificates tzdata && \
    adduser -D -u 10001 appuser

WORKDIR /app
COPY --from=builder /app/api ./api
COPY --from=builder /app/seed-games ./seed-games
COPY docker-entrypoint.sh ./docker-entrypoint.sh
RUN mkdir -p /app/uploads && chown -R appuser:appuser /app/uploads

USER appuser
EXPOSE 8080

ENTRYPOINT ["/bin/sh", "./docker-entrypoint.sh"]
