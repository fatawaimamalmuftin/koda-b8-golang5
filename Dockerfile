# stage 1
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY . .

RUN go mod tidy

RUN go build -o auth

# stage 2
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/auth .

CMD [ "./auth" ]