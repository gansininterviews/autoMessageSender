FROM golang:1.24.5 AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o auto-message-sender ./cmd/app

FROM debian:bookworm-slim
WORKDIR /app

RUN apt-get update && apt-get install -y curl && rm -rf /var/lib/apt/lists/*

COPY --from=builder /app/auto-message-sender .
COPY migrations ./migrations

COPY docs ./docs

COPY wait-for-it.sh .
RUN chmod +x wait-for-it.sh

EXPOSE 8081

CMD ["./wait-for-it.sh", "postgres:5432", "--", "./auto-message-sender"]