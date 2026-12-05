FROM golang:1.24-alpine AS builder

# Set environment variables
ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

USER 0
# Set working directory inside the container
WORKDIR /build

# Copy go.mod and go.sum files for dependency installation
RUN mkdir -p /conf/
COPY go.mod go.sum ./
COPY app.properties /conf/
COPY app.properties /

# Download dependencies
RUN go mod download

# Copy the entire application source
COPY . .
# Build the Go binary
RUN go build -o /app src/main.go

# Final lightweight stage
FROM alpine:3.21 AS final

# Copy the compiled binary from the builder stage
COPY --from=builder /app /bin/app
COPY --from=builder /app.properties /conf/

# Expose the application's port
EXPOSE 8080:8080

# Run the application
CMD ["bin/app"]