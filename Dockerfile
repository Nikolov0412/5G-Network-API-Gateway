# ---- 1. Build Stage ----
# Use an official Go image with Alpine Linux for a small build environment.
FROM golang:1.21-alpine as builder

# Set the working directory inside the container.
WORKDIR /app

# Copy go.mod and go.sum files and download dependencies.
# This step is separated to leverage Docker's layer caching.
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code into the container.
COPY . .

# Build the Go application.
# We use CGO_ENABLED=0 to create a statically-linked binary, which is essential for the final 'scratch' image.
RUN CGO_ENABLED=0 go build -o main .

# ---- 2. Production Stage ----
# Start from scratch for a minimal, highly secure final image.
FROM scratch

# Set the working directory to the root of the file system.
WORKDIR /

# Copy the compiled binary from the 'builder' stage.
COPY --from=builder /app/main .

# Expose the port your application listens on.
# The Gin framework defaults to port 8080.
EXPOSE 8080

# The command to run your application.
CMD ["./main"]
