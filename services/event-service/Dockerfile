FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY pkg/ ./pkg/
COPY services/event-service/ ./services/event-service/

RUN printf 'go 1.22\n\nuse (\n\t./pkg\n\t./services/event-service\n)\n' > go.work

WORKDIR /app/services/event-service

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/event-service ./cmd/main.go

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/event-service .
COPY --from=builder /app/services/event-service/migrations ./migrations

EXPOSE 3002

CMD ["./event-service"]
