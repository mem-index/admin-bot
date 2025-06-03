FROM golang:alpine AS builder
WORKDIR /app
COPY internal internal
COPY cmd cmd
COPY go.mod go.mod
COPY go.sum go.sum
RUN go build -o /bot ./cmd/main.go

FROM alpine:3.18
WORKDIR /app
COPY --from=builder /bot /app/bot
RUN apk add --no-cache gcompat
ENTRYPOINT ["/app/bot"]
