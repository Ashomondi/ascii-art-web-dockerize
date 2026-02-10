# Makefile

# Variables
APP_NAME=ascii-art-web
BUILD_DIR=build
CMD_PATH=cmd/main.go

# Metadata Variables (Auto-detected)
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_TIME ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

# Linker Flags (Injects metadata into the binary)
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.Commit=$(COMMIT) -X main.BuildTime=$(BUILD_TIME)"
# .PHONY explicitly declares these targets as abstract commands, not files.
# This prevents conflicts with the 'build' directory.
.PHONY: all build run clean docker-build docker-run

# Default target (runs when you just type 'make')
all: build

# 1. Build the binary locally into the build/ folder
build:
	@echo "Building $(APP_NAME) [Version: $(VERSION)]..."
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME) $(CMD_PATH)
	@echo "Build complete! Try running: ./$(BUILD_DIR)/$(APP_NAME) -version"

# 2. Run the local binary
run: build
	@echo "Starting application..."
	./$(BUILD_DIR)/$(APP_NAME)

# 3. Clean up build artifacts
clean:
	@echo "Cleaning up..."
	@rm -rf $(BUILD_DIR)
	@echo "Clean complete."

# 4. Build the Docker image
docker-build:
	@echo "Building Docker image..."
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg COMMIT=$(COMMIT) \
		--build-arg BUILD_TIME=$(BUILD_TIME) \
		-t $(APP_NAME):$(VERSION) \
		-t $(APP_NAME):latest .

# 5. Run the Docker container
docker-run:
	@echo "Running Docker container..."
	docker run -d -p 6969:8080 $(APP_NAME)

# TODO: docker-clean
