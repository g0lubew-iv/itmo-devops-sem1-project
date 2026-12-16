#!/bin/bash

set -euo pipefail

SERVER_IP="${SERVER_IP:-84.252.129.93}"
SSH_USER="${SSH_USER:-ubuntu}"
SSH_KEY="${SSH_KEY:-$HOME/.ssh/practicum/private}"

IMAGE_NAME="${IMAGE_NAME:-oneeyedjohn/prices-api:latest}"

DB_NAME="project-sem-1"
DB_USER="validator"
DB_PASSWORD="${DB_PASSWORD:-val1dat0r}"

API_PORT="${API_PORT:-8080}"

echo "Starting deployment..."
echo "Server: ${SSH_USER}@${SERVER_IP}"
echo "Image: ${IMAGE_NAME}"

if ! command -v ssh >/dev/null 2>&1; then
    echo "Error: SSH client is not installed."
    exit 1
fi

if [[ ! -f "$SSH_KEY" ]]; then
    echo "Error: SSH key not found: $SSH_KEY"
    exit 1
fi

if ! command -v curl >/dev/null 2>&1; then
    echo "Error: curl is not installed."
    exit 1
fi

printf -v REMOTE_DB_PASSWORD '%q' "$DB_PASSWORD"

echo "Connecting to remote server..."

ssh -i "$SSH_KEY" \
    -o BatchMode=yes \
    -o ConnectTimeout=10 \
    -o StrictHostKeyChecking=accept-new \
    "$SSH_USER@$SERVER_IP" \
    "DB_PASSWORD=${REMOTE_DB_PASSWORD} bash -s" <<'REMOTE'

set -euo pipefail

DB_NAME="project-sem-1"
DB_USER="validator"
IMAGE_NAME="${IMAGE_NAME:-oneeyedjohn/prices-api:latest}"

echo "Preparing Docker network..."

docker network inspect prices-network >/dev/null 2>&1 || \
    docker network create prices-network

echo "Preparing PostgreSQL volume..."

docker volume create prices-db-data >/dev/null

if docker container inspect prices-db >/dev/null 2>&1; then
    echo "PostgreSQL container already exists."
    docker start prices-db >/dev/null 2>&1 || true
else
    echo "Starting PostgreSQL..."

    docker run -d \
        --name prices-db \
        --network prices-network \
        --restart unless-stopped \
        -v prices-db-data:/var/lib/postgresql/data \
        -e POSTGRES_DB="$DB_NAME" \
        -e POSTGRES_USER="$DB_USER" \
        -e POSTGRES_PASSWORD="$DB_PASSWORD" \
        --health-cmd="pg_isready -U $DB_USER -d $DB_NAME" \
        --health-interval=5s \
        --health-timeout=5s \
        --health-retries=10 \
        postgres:16-alpine
fi

echo "Waiting for PostgreSQL..."

for i in $(seq 1 30); do
    STATUS=$(docker inspect \
        --format='{{.State.Health.Status}}' prices-db)

    if [[ "$STATUS" == "healthy" ]]; then
        break
    fi

    if [[ "$STATUS" == "unhealthy" ]]; then
        echo "Error: PostgreSQL is unhealthy."
        docker logs prices-db
        exit 1
    fi

    sleep 2
done

STATUS=$(docker inspect \
    --format='{{.State.Health.Status}}' prices-db)

if [[ "$STATUS" != "healthy" ]]; then
    echo "Error: PostgreSQL did not become healthy."
    docker logs prices-db
    exit 1
fi

echo "PostgreSQL is ready."

echo "Pulling application image..."

docker pull "$IMAGE_NAME"

echo "Replacing application container..."

docker rm -f prices-api >/dev/null 2>&1 || true

docker run -d \
    --name prices-api \
    --network prices-network \
    --restart unless-stopped \
    -p 8080:8080 \
    -e DB_HOST=prices-db \
    -e DB_PORT=5432 \
    -e DB_USER="$DB_USER" \
    -e DB_PASSWORD="$DB_PASSWORD" \
    -e DB_NAME="$DB_NAME" \
    -e APP_PORT=8080 \
    "$IMAGE_NAME"

echo "Deployment completed on remote server."

REMOTE

echo "Checking API health..."

for i in $(seq 1 15); do
    if curl --fail --silent "http://${SERVER_IP}:${API_PORT}/health"; then
        echo
        echo "API is healthy."
        exit 0
    fi

    sleep 2
done

echo "Error: API health check failed."
exit 1
