FROM golang:1.26 AS builder

WORKDIR /app

COPY . .
COPY go.mod go.sum /app

RUN CGO_ENABLED=0 go build -o /app/server

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/server .
COPY --from=builder /app/migrations ./migrations

CMD ["./server"]


