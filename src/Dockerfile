FROM golang:1.26-alpine AS builder

RUN apk add --no-cache gcc musl-dev linux-headers

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY ./ ./

RUN CGO_ENABLED=1 GOOS=linux go build -o xashloger ./cmd/app/main.go

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/xashloger .
COPY --from=builder /app/resources ./resources

RUN mkdir -p resources/config data storage
EXPOSE 8080
EXPOSE 27015/udp

CMD ["./xashloger"]