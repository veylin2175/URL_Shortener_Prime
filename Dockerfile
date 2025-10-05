FROM golang:1.23.6-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /url-shortener-prime ./cmd/url-shortener-prime

FROM alpine:3.18

WORKDIR /app

COPY --from=builder /url-shortener-prime /app/url-shortener-prime

COPY ./config ./config
COPY ./static ./static

RUN chmod +x /app/url-shortener-prime

EXPOSE 8080
EXPOSE 6060

CMD ["/app/url-shortener-prime"]