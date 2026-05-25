#Обернуть приложение в Docker и запустить через docker-compose.

FROM golang:1.26-alpine AS builder
ENV config=docker
WORKDIR /app

COPY ./ /app

RUN go mod download

RUN go build ./cmd/api/main.go

FROM golang:1.26-alpine AS runner

WORKDIR /app
COPY --from=builder /app .

ENV CONFIG_PATH=docker

EXPOSE 5000

CMD ["go", "run", "./cmd/api/"]