#!/bin/bash
cd "$(dirname "$0")"

echo "Starting M2Server..."
start /B "M2Server" cmd /c "go run cmd/m2server/main.go > m2server.log 2>&1"

sleep 2

echo "Starting RunGate..."
start /B "RunGate" cmd /c "go run cmd/rungate/main.go > rungate.log 2>&1"

sleep 2

echo "Running test..."
go run cmd/rg_test/main.go

echo "Test completed. Check logs for details."
