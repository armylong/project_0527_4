#!/bin/bash

set -e

echo "Starting database..."
docker-compose up -d

echo "Waiting for database to be ready..."
sleep 5

until docker-compose exec -T postgres pg_isready -U commitment_user -d commitment_risk; do
  echo "Waiting for postgres..."
  sleep 2
done

echo "Database is ready!"
