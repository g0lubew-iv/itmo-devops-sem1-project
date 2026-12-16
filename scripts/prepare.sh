
#!/bin/bash

set -euo pipefail

PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

IMAGE_NAME="oneeyedjohn/prices-api"
IMAGE_TAG="latest"

echo "Preparing project..."
echo "Project directory: $PROJECT_DIR"

if ! command -v docker >/dev/null 2>&1; then
    echo "Error: Docker is not installed."
    exit 1
fi

if ! docker info >/dev/null 2>&1; then
    echo "Error: Docker daemon is not running or inaccessible."
    exit 1
fi

echo "Building Docker image: ${IMAGE_NAME}:${IMAGE_TAG}"

docker build -t "${IMAGE_NAME}:${IMAGE_TAG}" "$PROJECT_DIR"

echo "Pushing Docker image to Docker Hub..."

docker push "${IMAGE_NAME}:${IMAGE_TAG}"

echo "Docker image successfully built and published."
