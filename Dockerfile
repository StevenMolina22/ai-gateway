# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /gateway ./cmd/gateway

# Runtime stage
FROM alpine:3.21

RUN apk --no-cache add ca-certificates
RUN adduser -D -u 1000 appuser

COPY --from=builder /gateway /gateway

USER appuser

EXPOSE 8080
ENTRYPOINT ["/gateway"]
