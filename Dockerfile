# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /api ./cmd/api && \
    CGO_ENABLED=0 go build -o /worker ./cmd/worker

# Runtime
FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /api /app/api
COPY --from=builder /worker /app/worker
EXPOSE 8080
# Default: run API; override with command to run worker
CMD ["/app/api"]
