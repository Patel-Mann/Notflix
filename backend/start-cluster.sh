#!/bin/bash

cd "$(dirname "$0")"

echo "Starting Notflix cluster with 4 nodes..."
echo "Using net/rpc for inter-node communication"
echo "Bully Algorithm: Highest node ID (node-4) becomes leader"
echo ""

cleanup() {
    echo "Stopping all nodes..."
    lsof -ti:8080 -ti:8081 -ti:8082 -ti:8083 -ti:18080 -ti:18081 -ti:18082 -ti:18083 2>/dev/null | xargs kill -9 2>/dev/null || true
    echo "Done"
}
trap cleanup EXIT INT TERM

lsof -ti:8080 -ti:8081 -ti:8082 -ti:8083 -ti:18080 -ti:18081 -ti:18082 -ti:18083 2>/dev/null | xargs kill -9 2>/dev/null || true
sleep 1

mkdir -p sqlite-data election-data

CLUSTER="127.0.0.1:8080,127.0.0.1:8081,127.0.0.1:8082,127.0.0.1:8083"
RPC_NODES="127.0.0.1:18080,127.0.0.1:18081,127.0.0.1:18082,127.0.0.1:18083"
export ELECTION_ENABLED=true
export CLUSTER_NODES=$CLUSTER
export RPC_NODES=$RPC_NODES

# Node 1 (priority: 1)
(
    # Prevent the parent script's EXIT trap from firing in this subshell.
    trap - EXIT INT TERM
    export NODE_ID=node-1
    export NODE_ADDR=127.0.0.1:8080
    export PORT=:8080
    export RPC_PORT=:18080
    export DB_PATH="$(pwd)/sqlite-data/node-8080.db"
    echo "Starting node-1 on :8080 (RPC on :18080)"
    exec go run .
) &
sleep 3

# Node 2 (priority: 2)
(
    # Prevent the parent script's EXIT trap from firing in this subshell.
    trap - EXIT INT TERM
    export NODE_ID=node-2
    export NODE_ADDR=127.0.0.1:8081
    export PORT=:8081
    export RPC_PORT=:18081
    export DB_PATH="$(pwd)/sqlite-data/node-8081.db"
    echo "Starting node-2 on :8081 (RPC on :18081)"
    exec go run .
) &
sleep 3

# Node 3 (priority: 3)
(
    # Prevent the parent script's EXIT trap from firing in this subshell.
    trap - EXIT INT TERM
    export NODE_ID=node-3
    export NODE_ADDR=127.0.0.1:8082
    export PORT=:8082
    export RPC_PORT=:18082
    export DB_PATH="$(pwd)/sqlite-data/node-8082.db"
    echo "Starting node-3 on :8082 (RPC on :18082)"
    exec go run .
) &
sleep 3

# Node 4 (priority: 4)
(
    # Prevent the parent script's EXIT trap from firing in this subshell.
    trap - EXIT INT TERM
    export NODE_ID=node-4
    export NODE_ADDR=127.0.0.1:8083
    export PORT=:8083
    export RPC_PORT=:18083
    export DB_PATH="$(pwd)/sqlite-data/node-8083.db"
    echo "Starting node-4 on :8083 (RPC on :18083)"
    exec go run .
) &

echo ""
echo "=========================================="
echo "Cluster running with 4 nodes!"
echo "HTTP: 8080-8083 | RPC: 18080-18083"
echo "=========================================="
echo ""
echo "Press Ctrl+C to stop all nodes"
echo ""

wait
