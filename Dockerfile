# Используем базовый образ golang для сборки приложения
FROM golang:1.23.10-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o web-service ./main/main.go

FROM alpine:latest

WORKDIR /root/

COPY --from=build /app/web-service .

CMD ["./web-service"]

