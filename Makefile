# Makefile for Golang + Next.js + MySQL Starter Pack

.PHONY: help dev backend frontend mysql build stop logs tidy lint test clean

help:
	@echo "========================================================================"
	@echo " Pure Go + Next.js + MySQL + JWT HttpOnly Cookie Starter Pack - Makefile"
	@echo "========================================================================"
	@echo "Available commands:"
	@echo "  make dev        - Run backend and frontend concurrently for local dev"
	@echo "  make backend    - Start Go backend locally"
	@echo "  make frontend   - Start Next.js frontend locally"
	@echo "  make mysql      - Start only MySQL docker container in background"
	@echo "  make build      - Build all docker containers"
	@echo "  make stop       - Stop and remove all docker containers"
	@echo "  make logs       - Tail logs from all docker containers"
	@echo "  make tidy       - Run 'go mod tidy' in backend directory"
	@echo "  make lint       - Run code linting for backend and frontend"
	@echo "  make test       - Run backend test suite"
	@echo "  make clean      - Clean up temporary files, build outputs, and caches"
	@echo "========================================================================"

# Run backend and frontend concurrently (requires make -j support, or runs sequentially)
dev:
	@echo "Starting dev environment (Backend & Frontend)..."
	$(MAKE) -j 2 backend frontend

# Run Go Backend locally
backend:
	@echo "Starting backend server..."
	cd backend && go run cmd/api/main.go

# Run Next.js Frontend locally
frontend:
	@echo "Starting frontend server..."
	cd frontend && npm run dev

# Start MySQL Docker Container
mysql:
	@echo "Starting MySQL database container..."
	docker compose up -d mysql

# Build Docker Containers
build:
	@echo "Building docker containers..."
	docker compose build

# Stop Docker Compose Services
stop:
	@echo "Stopping docker services..."
	docker compose down

# Tail logs of running Docker Containers
logs:
	docker compose logs -f

# Run 'go mod tidy'
tidy:
	@echo "Running go mod tidy..."
	cd backend && go mod tidy

# Run Lint for both Backend & Frontend
lint:
	@echo "=== Linting Backend ==="
	cd backend && go vet ./...
	@echo "=== Linting Frontend ==="
	cd frontend && npm run lint

# Run Backend Tests
test:
	@echo "Running tests..."
	cd backend && go test -v ./...

# Clean build outputs and caches
clean:
	@echo "Cleaning up build directories..."
	# Clean Go binary outputs
	rm -rf backend/bin backend/tmp backend/main
	# Clean Next.js build directories
	rm -rf frontend/.next frontend/out
	@echo "Clean completed."
