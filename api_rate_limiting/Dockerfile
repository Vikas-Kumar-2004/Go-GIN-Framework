# -------------------------------
# Build Stage
# -------------------------------
# Use lightweight Golang Alpine image 
FROM golang:1.26.2-alpine AS builder

# Set working directory inside container
WORKDIR /app

# Copy go.mod and go.sum first
# This helps Docker cache dependencies
COPY go.mod go.sum ./

# Download all Go dependencies
RUN go mod download

# Copy complete source code from host machine
# to container working directory
COPY . .

COPY .env .

# Build Go binary
# CGO_ENABLED=0 -> creates static binary
# GOOS=linux -> target OS
# GOARCH=amd64 -> target architecture
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app

# -------------------------------
# Runtime Stage
# -------------------------------
# Small lightweight runtime image
FROM alpine:latest

# Set working directory
WORKDIR /app

# Copy built binary from builder stage
COPY --from=builder /app/app .

# Expose application port
EXPOSE 8080

# Run application
CMD ["./app"]