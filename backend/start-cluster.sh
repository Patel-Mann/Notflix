#!/bin/bash

# Notflix Cluster Startup Script
# Starts 3 backend nodes with Lamport timestamp-based leader election

cd "$(dirname "$0")"

cleanup() {
    echo "Stopping all nodes..."
    pkill -f "notflix.*backend" 2>/dev/null
    rm -f /tmp/notflix-*.db
    echo "Done"
}

trap cleanup EXIT INT TERM

CLUSTER="127.0.0.1:8080,127.0.0.1:8081,127.0.0.1:8082"

echo "Starting Notflix cluster..."

export ELECTION_ENABLED=true
export CLUSTER_NODES=$CLUSTER

# Node 1
export NODE_ID=node-1
export NODE_ADDR=127.0.0.1:8080
export DB_PATH=/tmp/notflix-1.db
echo "Starting node-1 on :8080"
go run . &
sleep 1

# Node 2
export NODE_ID=node-2
export NODE_ADDR=127.0.0.1:8081
export DB_PATH=/tmp/notflix-2.db
echo "Starting node-2 on :8081"
go run . &
sleep 1

# Node 3
export NODE_ID=node-3
export NODE_ADDR=127.0.0.1:8082
export DB_PATH=/tmp/notflix-3.db
echo "Starting node-3 on :8082"
go run . &

echo ""
echo "Cluster running!"
echo "  curl http://localhost:8080/cluster/info"
echo "  curl http://localhost:8081/cluster/info"
echo "  curl http://localhost:8082/cluster/info"
echo ""
echo "Press Ctrl+C to stop"

wait
