# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod ./
# Download dependencies (if any)
RUN go mod download 2>/dev/null || true

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /maven-build-runner .

# Runtime stage
FROM eclipse-temurin:17-jdk

# Install Maven and Git
RUN apt-get update && apt-get install -y \
    maven \
    git \
    && rm -rf /var/lib/apt/lists/*

# Create app directory
WORKDIR /app

# Copy the binary from builder stage
COPY --from=builder /maven-build-runner /usr/local/bin/maven-build-runner

# Create directory for build output
RUN mkdir -p /output

# Set environment variables
ENV MAVEN_OPTS="-Xmx512m"

# Default entrypoint
ENTRYPOINT ["maven-build-runner"]

# Default command shows help
CMD ["--help"]
