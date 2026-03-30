#!/bin/bash

# Notflix Cluster Startup Script
# Starts 4 backend nodes with Bully Algorithm-based leader election

cd "$(dirname "$0")"

# Cleanup function
cleanup() {
    echo "Stopping all nodes..."
    lsof -ti:8080 -ti:8081 -ti:8082 -ti:8083 2>/dev/null | xargs kill -9 2>/dev/null || true
    rm -rf ./sqlite-data 2>/dev/null || true
    rm -rf ./election-data 2>/dev/null || true
    echo "Done"
}

trap cleanup EXIT INT TERM

# Clean up any existing processes
echo "Cleaning up any existing processes..."
lsof -ti:8080 -ti:8081 -ti:8082 -ti:8083 2>/dev/null | xargs kill -9 2>/dev/null || true
sleep 2

CLUSTER="127.0.0.1:8080,127.0.0.1:8081,127.0.0.1:8082,127.0.0.1:8083"

echo "Starting Notflix cluster with 4 nodes..."
echo "Bully Algorithm: Highest node ID (node-4) becomes leader"
echo ""

export ELECTION_ENABLED=true
export CLUSTER_NODES=$CLUSTER

# Node 1 (Lowest priority)
export NODE_ID=node-1
export NODE_ADDR=127.0.0.1:8080
export PORT=:8080
export DB_PATH=./sqlite-data/node-8080.db
echo "Starting node-1 on :8080 (priority: 1)"
go run . &
sleep 2

# Node 2
export NODE_ID=node-2
export NODE_ADDR=127.0.0.1:8081
export PORT=:8081
export DB_PATH=./sqlite-data/node-8081.db
echo "Starting node-2 on :8081 (priority: 2)"
go run . &
sleep 2

# Node 3
export NODE_ID=node-3
export NODE_ADDR=127.0.0.1:8082
export PORT=:8082
export DB_PATH=./sqlite-data/node-8082.db
echo "Starting node-3 on :8082 (priority: 3)"
go run . &
sleep 2

# Node 4 (Highest priority - should become leader)
export NODE_ID=node-4
export NODE_ADDR=127.0.0.1:8083
export PORT=:8083
export DB_PATH=./sqlite-data/node-8083.db
echo "Starting node-4 on :8083 (priority: 4 - will become leader)"
go run . &

echo ""
echo "=========================================="
echo "Cluster running with 4 nodes!"
echo "=========================================="
echo ""
echo "Check cluster status:"
echo "  curl http://localhost:8080/cluster/info"
echo "  curl http://localhost:8081/cluster/info"
echo "  curl http://localhost:8082/cluster/info"
echo "  curl http://localhost:8083/cluster/info"
echo ""
echo "Check replication status:"
echo "  curl http://localhost:8080/replication/status"
echo ""
echo "Press Ctrl+C to stop all nodes"
echo ""

wait
