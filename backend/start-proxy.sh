#!/bin/bash

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$SCRIPT_DIR"

echo "Starting Notflix Proxy..."
cd proxy

export BACKEND_NODES="127.0.0.1:8080,127.0.0.1:8081,127.0.0.1:8082,127.0.0.1:8083"
export PROXY_PORT=8090

go run .

echo "Proxy exited!"
