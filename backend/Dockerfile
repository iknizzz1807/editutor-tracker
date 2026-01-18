FROM golang:1.23-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache gcc musl-dev

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build
RUN CGO_ENABLED=1 GOOS=linux go build -o main .

# Runtime stage
FROM alpine:latest

WORKDIR /app

# Install ca-certificates for HTTPS and sqlite
RUN apk --no-cache add ca-certificates sqlite

# Copy binary
COPY --from=builder /app/main .

# Create data directory
RUN mkdir -p /app/data /app/knowledge

EXPOSE 8080

CMD ["./main"]
