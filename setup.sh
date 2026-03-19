#!/bin/bash

# CodeWeave Development Setup Script

set -e

MODE=${1:-prod}

compose_cmd() {
    if command -v docker-compose >/dev/null 2>&1; then
        docker-compose "$@"
    else
        docker compose "$@"
    fi
}

echo "🚀 CodeWeave Setup"
echo "=================="

# Check Docker
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed. Please install Docker first."
    exit 1
fi

# Check Docker Compose
if ! command -v docker-compose &> /dev/null && ! docker compose version &> /dev/null; then
    echo "❌ Docker Compose is not installed. Please install Docker Compose first."
    exit 1
fi

echo "✅ Docker and Docker Compose found"

# Setup directories
echo "📁 Creating directories..."
mkdir -p backend frontend docker

# Create env file
if [ ! -f .env ]; then
    echo "📝 Creating .env file..."
    cp .env.example .env
    echo "Created .env - please update with your settings"
fi

# Start services
echo "🐳 Starting Docker Compose services..."
if [ "$MODE" = "dev" ]; then
    compose_cmd -f docker-compose.yml -f docker-compose.dev.yml up -d
else
    compose_cmd up -d
fi

echo ""
echo "✅ Setup complete!"
echo ""
echo "Services:"
echo "  Frontend: http://localhost:3000"
echo "  Backend:  http://localhost:8080"
echo "  PostgreSQL: localhost:5433"
echo ""
if [ "$MODE" = "dev" ]; then
    echo "Hot reload mode enabled for backend + frontend"
    echo "Start command used: ./setup.sh dev"
    echo ""
fi
echo "View logs:"
echo "  docker compose logs -f backend"
echo "  docker compose logs -f frontend"
echo ""
echo "Stop services:"
if [ "$MODE" = "dev" ]; then
    echo "  docker compose -f docker-compose.yml -f docker-compose.dev.yml down"
else
    echo "  docker compose down"
fi
