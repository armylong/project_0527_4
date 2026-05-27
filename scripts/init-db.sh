#!/bin/bash

echo "Initializing database with seed data..."
go run src/main.go --migrate --seed

echo "Database initialization completed!"
