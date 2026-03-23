FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY pkg/ ./pkg/
COPY services/connection-service/ ./services/connection-service/

RUN printf 'go 1.22\n\nuse (\n\t./pkg\n\t./services/connection-service\n)\n' > go.work

WORKDIR /app/services/connection-service

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/connection-service ./cmd/main.go

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/connection-service .
COPY --from=builder /app/services/connection-service/migrations ./migrations

EXPOSE 3004

CMD ["./connection-service"]
