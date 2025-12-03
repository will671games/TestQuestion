FROM golang:1.24-alpine AS builder

WORKDIR /app

# Установка goose для миграций
RUN go install github.com/pressly/goose/v3/cmd/goose@latest

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Сборка приложения
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/app ./source/cmd/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates postgresql-client

WORKDIR /root/

# Копируем бинарник и goose
COPY --from=builder /app/bin/app .
COPY --from=builder /go/bin/goose /usr/local/bin/goose

# Копируем миграции
COPY migrations ./migrations

EXPOSE 8080

CMD ["./app"]


