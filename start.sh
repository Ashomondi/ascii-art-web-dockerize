#!/usr/bin/env bash

# --- Configuration ---
APP_NAME="ascii-art-web"
PORT=6969
CONTAINER_NAME="ascii-art-web-dockerize"

# --- Metadata Extraction ---
# Get current git commit and time for the build args
VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")

echo "=========================================="
echo "   Building & Starting $APP_NAME"
echo "   Version: $VERSION"
echo "   Commit:  $COMMIT"
echo "=========================================="

# 1. Cleanup Old Containers
# Check if a container with the same name is running or exists
if [ "$(docker ps -aq -f name=$CONTAINER_NAME)" ]; then
  echo "Stopping and removing existing container: $CONTAINER_NAME..."
  docker stop $CONTAINER_NAME >/dev/null
  docker rm $CONTAINER_NAME >/dev/null
fi

# 2. Build the Docker Image
echo "Building Docker image..."
docker build \
  --build-arg VERSION="$VERSION" \
  --build-arg COMMIT="$COMMIT" \
  --build-arg BUILD_TIME="$BUILD_TIME" \
  -t $APP_NAME:latest .

# Check if build succeeded
if [ $? -ne 0 ]; then
  echo "❌ Docker build failed! Aborting."
  exit 1
fi

# 3. Run the Container
echo "Starting container on port $PORT..."
docker run -d \
  --name $CONTAINER_NAME \
  -p $PORT:8080 \
  $APP_NAME:latest

# 4. Verification
if [ $? -eq 0 ]; then
  echo "✅ Server is up and running!"
  echo "   URL: http://localhost:$PORT"
  echo "   Logs: docker logs -f $CONTAINER_NAME"
else
  echo "❌ Failed to start container."
  exit 1
fi
