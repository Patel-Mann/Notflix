#!/bin/bash

# Stop Notflix Cluster Script
# Kills all processes on ports 8080-8083 and cleans up

echo "Stopping Notflix cluster..."

# Kill processes on HTTP ports and RPC ports
lsof -ti:8080 -ti:8081 -ti:8082 -ti:8083 -ti:18080 -ti:18081 -ti:18082 -ti:18083 2>/dev/null | xargs kill -9 2>/dev/null || true

# Clean up database files
rm -rf ./sqlite-data 2>/dev/null || true

# Clean up election data
rm -rf ./election-data 2>/dev/null || true

sleep 1

# Verify ports are free
if lsof -i:8080 -i:8081 -i:8082 -i:8083 -i:18080 -i:18081 -i:18082 -i:18083 2>/dev/null | grep -q LISTEN; then
    echo "Warning: Some ports may still be in use"
else
    echo "All ports (8080-8083, 18080-18083) are now free"
fi

echo "Cluster stopped and cleaned"
