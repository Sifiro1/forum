#!/bin/sh
# Build and run forum with Docker
set -e
echo "Building Docker image..."
docker image build -t forum:latest .
echo "Stopping existing container (if any)..."
docker container rm -f forum 2>/dev/null || true
echo "Starting container..."
docker container run -d -p 8080:8080 --name forum forum:latest
echo "Done. Forum is running at http://localhost:8080"
docker ps -a | grep forum
