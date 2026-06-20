FROM golang:1.26 AS builder

WORKDIR /app

COPY go.mod .
COPY go.sum .

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -o setup \
    ./cmd/setup

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/setup .

CMD ["./setup"]