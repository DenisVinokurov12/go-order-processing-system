# build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o ./bin/order-service ./order-service/cmd/app

# runtime stage
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/bin/order-service .

EXPOSE 50052

CMD ["./order-service"]