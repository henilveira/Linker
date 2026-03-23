FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git

WORKDIR /build

# Copy shared package
COPY pkg/ pkg/

# Copy user-service
COPY services/user-service/ services/user-service/

# Create a go.work scoped to only this service + pkg
RUN printf 'go 1.22\n\nuse (\n\t./pkg\n\t./services/user-service\n)\n' > go.work

WORKDIR /build/services/user-service

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app ./cmd/main.go

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /

COPY --from=builder /app /app
COPY --from=builder /build/services/user-service/migrations /migrations

EXPOSE 3001

CMD ["/app"]
