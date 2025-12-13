#!/bin/bash

echo "🚀 Setting up SSO Service..."

# Check if .env exists
if [ ! -f .env ]; then
    echo "📝 Creating .env file from env.example..."
    cp env.example .env
    echo "✅ .env file created. Please review and update if needed."
fi

# Start SQL Server
echo "🐳 Starting SQL Server..."
docker compose up -d sqlserver

# Wait for SQL Server to be ready
echo "⏳ Waiting for SQL Server to be ready..."
sleep 15

# Check SQL Server health
echo "🔍 Checking SQL Server health..."
for i in {1..30}; do
    if docker compose exec -T sqlserver /opt/mssql-tools/bin/sqlcmd -S localhost -U sa -P "${DB_PASSWORD:-Moh8357344}" -Q "SELECT 1" &> /dev/null; then
        echo "✅ SQL Server is ready!"
        break
    fi
    echo "   Attempt $i/30..."
    sleep 2
done

# Build and start SSO API
echo "🔨 Building SSO API..."
docker compose build sso-api

echo "🚀 Starting SSO API..."
docker compose up -d sso-api

# Wait a bit for the API to start
sleep 5

# Check API health
echo "🔍 Checking API health..."
for i in {1..10}; do
    if curl -s http://localhost:8080/health > /dev/null; then
        echo "✅ SSO API is running!"
        break
    fi
    echo "   Attempt $i/10..."
    sleep 2
done

echo ""
echo "✅ Setup complete!"
echo ""
echo "📋 Next steps:"
echo "1. Create a test user by running:"
echo "   docker compose exec sso-api /app/sso create-user"
echo "   OR use the create-test-user.go script"
echo ""
echo "2. Open the frontend:"
echo "   http://localhost:8080"
echo ""
echo "3. View logs:"
echo "   docker compose logs -f sso-api"
echo ""


