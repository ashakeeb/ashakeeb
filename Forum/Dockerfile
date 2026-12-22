# Build stage
FROM golang:1.26-bookworm AS builder

WORKDIR /app

# Install the C compiler required by go-sqlite3
RUN apt-get update && apt-get install -y gcc libc6-dev

# Copy project files
COPY . .

# Build the application
RUN CGO_ENABLED=1 go build -o forum .

# Run stage
FROM debian:bookworm-slim

WORKDIR /app

# Copy the compiled application
COPY --from=builder /app/forum .

# Copy website files
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static

# Create database directory
RUN mkdir -p /app/database

EXPOSE 8080

CMD ["./forum"]
