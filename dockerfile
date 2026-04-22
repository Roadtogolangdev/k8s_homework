# Stage 1: сборка
FROM golang:1.23-alpine AS builder
WORKDIR /app

# Копируем зависимости отдельно — Docker кэширует слои
# Если main.go изменился, но go.mod нет — зависимости не перекачиваются
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o pulse-api .

# Stage 2: минимальный образ для запуска
FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/pulse-api .

EXPOSE 8080
CMD ["./pulse-api"]