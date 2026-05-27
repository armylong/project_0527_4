#!/bin/bash

set -e

echo "Resetting database..."
go run src/main.go --reset

echo "Database reset completed!"
