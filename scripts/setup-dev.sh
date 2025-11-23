#!/bin/bash

set -e

echo "🚀 Setting up KAL Blog Development Environment"
echo "=============================================="

# Colors for better output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Helper functions
print_info() {
    echo -e "${GREEN}✅${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}⚠️${NC} $1"
}

print_error() {
    echo -e "${RED}❌${NC} $1"
}

# 1. Check if Docker is running
print_info "Checking Docker..."
if ! docker info > /dev/null 2>&1; then
    print_error "Docker is not running. Please start Docker Desktop and try again."
    exit 1
fi
print_info "Docker is running"

# 2. Check if docker-compose.yml exists
print_info "Checking docker-compose.yml..."
if [ ! -f "docker-compose.yml" ]; then
    print_error "docker-compose.yml not found in current directory"
    echo "Current directory: $(pwd)"
    echo "Files in current directory:"
    ls -la
    exit 1
fi
print_info "docker-compose.yml found"

# 3. Check Docker Compose version
print_info "Checking Docker Compose version..."
if command -v docker-compose &> /dev/null; then
    DOCKER_COMPOSE_CMD="docker-compose"
    print_info "Using docker-compose (legacy)"
elif docker compose version &> /dev/null; then
    DOCKER_COMPOSE_CMD="docker compose"
    print_info "Using docker compose (new version)"
else
    print_error "Neither 'docker-compose' nor 'docker compose' commands are available"
    exit 1
fi

# 4. Stop any existing containers to avoid conflicts
print_info "Stopping any existing KAL Blog containers..."
$DOCKER_COMPOSE_CMD down > /dev/null 2>&1 || true

# 5. Start database services
print_info "Starting KAL Blog database services..."
if $DOCKER_COMPOSE_CMD up -d; then
    print_info "Database services started successfully"
else
    print_error "Failed to start database services"
    echo "Debugging information:"
    echo "Docker Compose command: $DOCKER_COMPOSE_CMD"
    echo "Docker Compose version:"
    $DOCKER_COMPOSE_CMD --version || echo "Cannot get version"
    exit 1
fi

# 6. Wait for database to be ready with better checking
print_info "Waiting for KAL Blog database to be ready..."
MAX_RETRIES=30
RETRY_COUNT=0

while [ $RETRY_COUNT -lt $MAX_RETRIES ]; do
    if docker exec kal_blog_db pg_isready -U postgres > /dev/null 2>&1; then
        print_info "KAL Blog database is ready!"
        break
    else
        RETRY_COUNT=$((RETRY_COUNT + 1))
        echo "Attempt $RETRY_COUNT/$MAX_RETRIES - Database not ready yet..."
        sleep 2
    fi
done

if [ $RETRY_COUNT -eq $MAX_RETRIES ]; then
    print_error "KAL Blog database failed to become ready after $MAX_RETRIES attempts"
    echo "Checking container status:"
    docker ps -a
    echo "Database logs:"
    docker logs kal_blog_db
    exit 1
fi

# 7. Check if migrations directory exists
print_info "Checking KAL Blog migrations..."
if [ ! -f "migrations/001_initial_schema.sql" ]; then
    print_error "Migration file not found: migrations/001_initial_schema.sql"
    echo "Current directory: $(pwd)"
    echo "Migrations directory contents:"
    ls -la migrations/ || echo "Migrations directory doesn't exist"
    exit 1
fi
print_info "KAL Blog migration file found"

# 8. Run migrations
print_info "Running KAL Blog database migrations..."
if go run scripts/migrate.go; then
    print_info "KAL Blog migrations completed successfully"
else
    print_error "KAL Blog migrations failed"
    echo "Check if:"
    echo "1. Go is installed: go version"
    echo "2. Dependencies are installed: go mod download"
    echo "3. Database connection settings are correct in .env file"
    exit 1
fi

print_info "✅ KAL Blog setup complete!"
echo ""
echo "🎯 Next steps:"
echo "  1. Copy .env.example to .env (if not already done)"
echo "  2. Run: go run cmd/api/main.go"
echo "  3. Test: curl http://localhost:8080/health"
echo ""
echo "📊 To check services:"
echo "  docker ps"
echo "📝 To view logs:"
echo "  $DOCKER_COMPOSE_CMD logs -f"
echo ""
echo "🌐 KAL Blog will be available at: http://localhost:8080"