#!/bin/bash

# Convenience script to start the API server

PORT="${1:-8080}"

echo "Building..."
go build -o fetch || exit 1

echo ""
echo "Starting API server on port $PORT..."
echo "Press Ctrl+C to stop"
echo ""

./fetch serve "$PORT"
