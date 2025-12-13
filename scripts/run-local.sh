#!/bin/bash

echo "🚀 Running SSO Service Locally..."

# Load environment variables
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

# Start SQL Server in Docker
echo "🐳 Starting SQL Server..."
docker compose up -d sqlserver

# Wait for SQL Server
echo "⏳ Waiting for SQL Server..."
sleep 15

# Run migrations and create test user
echo "📦 Setting up database..."

# Create test user
echo "👤 Creating test user..."
go run scripts/create-test-user.go

# Run the application
echo "🚀 Starting SSO API..."
go run cmd/server/main.go


