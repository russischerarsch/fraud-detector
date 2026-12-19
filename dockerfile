FROM golang:1.26 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o server

FROM alpine:latest 

WORKDIR /app

COPY --from=builder /app/server .
COPY --from=builder /app/migrations ./migrations

CMD ["./server"]
