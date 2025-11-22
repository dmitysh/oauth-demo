FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod .
COPY go.sum .

RUN go mod download

COPY cmd cmd
COPY internal internal


ENV CGO_ENABLED=0
RUN go build -o oauth-demo ./cmd/oauth-demo/main.go

FROM alpine:latest

RUN apk update


COPY --from=builder /app/oauth-demo oauth-demo
COPY files files

EXPOSE 8080

CMD ["./oauth-demo"]
