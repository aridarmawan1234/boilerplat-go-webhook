FROM golang:1.25-alpine

WORKDIR /app

ENV GODEBUG=netdns=go+v4

COPY go.mod go.sum ./
RUN go mod tidy

COPY . .

RUN go build -o app ./cmd/api

CMD ["./app"]