# build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o ./bin/auth-service ./auth-service/cmd/app

# runtime stage
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/bin/auth-service .

EXPOSE 50051

CMD ["./auth-service"]