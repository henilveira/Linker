FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY pkg/ ./pkg/
COPY services/bracelet-service/ ./services/bracelet-service/

RUN printf 'go 1.22\n\nuse (\n\t./pkg\n\t./services/bracelet-service\n)\n' > go.work

WORKDIR /app/services/bracelet-service

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /bracelet-service ./cmd/main.go

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /bracelet-service .
COPY --from=builder /app/services/bracelet-service/migrations ./migrations

EXPOSE 3003

CMD ["./bracelet-service"]
