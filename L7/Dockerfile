FROM golang:1.26 AS builder
LABEL authors="maxim"

WORKDIR /L7

COPY go.mod ./
RUN go mod tidy && go mod download

COPY . .

ENV CGO_ENABLED=0 GOOS=linux
RUN go build -o demonstrate && go test -v ./...

FROM ubuntu:latest

WORKDIR /L7

COPY --from=builder /L7/demonstrate .

CMD ["./demonstrate"]
