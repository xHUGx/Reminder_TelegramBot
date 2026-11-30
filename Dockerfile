# --- Этап 1: Сборка бинарника ---
FROM golang:1.27-alpine AS builder
LABEL authors="desgr"

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/reminder_bot ./cmd/bot

# --- Этап 2: Лёгкий образ для запуска ---
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/
COPY --from=builder /app/reminder_bot .

CMD ["./reminder_bot"]
