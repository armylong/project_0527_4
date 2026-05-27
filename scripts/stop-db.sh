#!/bin/bash

set -e

echo "Stopping database..."
docker-compose down

echo "Database stopped!"
