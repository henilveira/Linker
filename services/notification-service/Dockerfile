FROM golang:1.22-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY pkg/ ./pkg/
COPY services/notification-service/ ./services/notification-service/

RUN printf 'go 1.22\n\nuse (\n\t./pkg\n\t./services/notification-service\n)\n' > go.work

WORKDIR /app/services/notification-service

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /notification-service ./cmd/main.go

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /notification-service .
COPY --from=builder /app/services/notification-service/migrations ./migrations

EXPOSE 3005

CMD ["./notification-service"]
