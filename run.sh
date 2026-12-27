#!/bin/bash

set -e

CONFIG="${1:-config.json}"
PIDS=()

cleanup() {
    echo "Stopping all nodes..."

    for pid in "${PIDS[@]}"; do
        kill -TERM "$pid" 2>/dev/null || true
    done

    wait
}

trap 'cleanup; exit 0' SIGINT SIGTERM

# Build the application
echo "Building gossip application..."
go build -o build/gossip .

# Create logs directory
mkdir -p logs

# Retrieve peer IDs from configuration
PEERS=$(jq -r '.peers | keys[]' "$CONFIG")

# Start all nodes
for id in $PEERS; do
    echo "Starting node $id..."

    ./build/gossip --id "$id" --config "$CONFIG" \
        > "logs/node_${id}.log" 2>&1 &

    PIDS+=($!)
done

echo "All nodes started."
echo "Press Ctrl+C to stop all nodes."

wait
