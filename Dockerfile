# Use the official Golang image as the base
FROM golang:1.24-alpine AS builder

WORKDIR /app


# Copy the source code including vendor directory
COPY . .

# Build the Go app using vendored dependencies
RUN go build -mod=vendor -o app ./cmd/1337b04rd/main.go

# Use a minimal image for running
FROM alpine:latest
WORKDIR /app

# Copy the built binary from builder
COPY --from=builder /app/app .
COPY templates/ templates/

# Expose port (change if your app uses a different port)
EXPOSE 8080

# Command to run the executable
CMD ["./app"]
