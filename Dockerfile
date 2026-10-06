FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY main.go ./

RUN go build -o app .

FROM alpine:3.22

WORKDIR /app

COPY --from=builder /app/app .

EXPOSE 8081

CMD ["./app"]