#!/bin/bash

echo "Running all tests..."

echo "Running unit tests..."
go test ./tests/unit/... -v

echo "Running integration tests..."
go test ./tests/integration/... -v

echo "Running API tests..."
go test ./tests/api/... -v

echo "All tests completed!"
