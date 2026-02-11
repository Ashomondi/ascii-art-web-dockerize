## STAGE 1: Build the binary
# We use the official (fully qualified) Go image to compile the application
FROM docker.io/library/golang:1.24-alpine AS builder 

# Set the working directory inside the container
WORKDIR /app

# Copy dependency files to container first (better caching)
COPY go.mod ./
# COPY go.sum ./

# Download dependencies
RUN go mod download # unnecessary because Ascii-art-web does not use 3rd party routers

# Copy the source code to the container
COPY . .

# Build with metadata injection
# We accept build arguments from the Makefile
ARG VERSION=dev
ARG COMMIT=none
ARG BUILD_TIME=unknown

# Compile for Linux with static linking (essential for minimal images)
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags "-X main.Version=${VERSION} -X main.Commit=${COMMIT} -X main.BuildTime=${BUILD_TIME}" \
    -o /app/build/ascii-art-web cmd/main.go

## STAGE 2: Create the final lean image (still using fully qualified name)
FROM docker.io/library/alpine:latest

# --- INDUSTRY STANDARD METADATA (OCI LABELS) ---
LABEL org.opencontainers.image.title="ascii-art-web"
LABEL org.opencontainers.image.description="A simple, modular Go HTTP web ASCII art text generator \
written in Go (Golang), that converts provided text to an ascii art styled banner."
LABEL org.opencontainers.image.authors="Haji Ibrahim <hajisml@outlook.com> \
Ashley Omondi <adhiamboa745@gmail.com>"
LABEL org.opencontainers.image.source="https://learn.zone01kisumu.ke/git/ashomondi/ascii-art-web-dockerize"
LABEL org.opencontainers.image.version="${VERSION}"
LABEL org.opencontainers.image.licenses="MIT"
# -----------------------------------------------

WORKDIR /root/

# Copy only the compiled binary from the builder stage
COPY --from=builder /app/build/ascii-art-web .

# Copy static assets and templates (Required for app to run)
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static

# Expose port
EXPOSE 8080

# Command to run the executable
CMD ["./ascii-art-web"]
