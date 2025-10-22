.PHONY: help install dev start stop clean atlas backend frontend all

# Default target
.DEFAULT_GOAL := help

# Help target
help:
	@echo "Available commands:"
	@echo "  make install  - Install dependencies for all services"
	@echo "  make dev      - Run all services in development mode (blocking)"
	@echo "  make start    - Start all services in background"
	@echo "  make stop     - Stop all background services"
	@echo "  make atlas    - Run atlas-service only"
	@echo "  make backend  - Run go-backend only"
	@echo "  make frontend - Run react-frontend only"
	@echo "  make clean    - Clean all build artifacts"
	@echo "  make all      - Install and start all services"

# Install dependencies for all services
install:
	@echo "Installing dependencies..."
	@echo "\n📦 Installing Atlas service dependencies..."
	cd atlas-service && npm install
	@echo "\n📦 Installing Go dependencies..."
	cd go-project && go mod download
	@echo "\n📦 Installing Frontend dependencies..."
	cd react-frontend && npm install
	@echo "\n✅ All dependencies installed!"

# Run Atlas service
atlas:
	@echo "🚀 Starting Atlas service on port 9875..."
	cd atlas-service && npm run dev

# Run Go backend
backend:
	@echo "🚀 Starting Go backend on port 9876..."
	cd go-project && make run

# Run React frontend
frontend:
	@echo "🚀 Starting React frontend on port 5173..."
	cd react-frontend && npm run dev

# Run all services (blocking - use Ctrl+C to stop)
dev:
	@echo "🚀 Starting all services..."
	@echo "⚠️  This will run in the foreground. Press Ctrl+C to stop all services."
	@echo ""
	@trap 'kill 0' EXIT; \
	(cd atlas-service && npm run dev) & \
	(cd go-project && make run) & \
	(cd react-frontend && npm run dev) & \
	wait

# Start all services in background
start:
	@echo "🚀 Starting all services in background..."
	@mkdir -p logs pids
	@cd atlas-service && npm run dev > ../logs/atlas.log 2>&1 & echo $$! > ../pids/atlas.pid
	@cd go-project && make run > ../logs/backend.log 2>&1 & echo $$! > ../pids/backend.pid
	@cd react-frontend && npm run dev > ../logs/frontend.log 2>&1 & echo $$! > ../pids/frontend.pid
	@echo "✅ All services started!"
	@echo ""
	@echo "Service URLs:"
	@echo "  Atlas Service: http://localhost:9875"
	@echo "  Go Backend:    http://localhost:9876"
	@echo "  Frontend:      http://localhost:5173"
	@echo ""
	@echo "Logs are in ./logs/"
	@echo "Use 'make stop' to stop all services"

# Stop all background services
stop:
	@echo "🛑 Stopping all services..."
	@if [ -f pids/atlas.pid ]; then kill `cat pids/atlas.pid` 2>/dev/null || true; rm pids/atlas.pid; fi
	@if [ -f pids/backend.pid ]; then kill `cat pids/backend.pid` 2>/dev/null || true; rm pids/backend.pid; fi
	@if [ -f pids/frontend.pid ]; then kill `cat pids/frontend.pid` 2>/dev/null || true; rm pids/frontend.pid; fi
	@pkill -f "atlas-service" || true
	@pkill -f "go-project" || true
	@pkill -f "vite" || true
	@echo "✅ All services stopped!"

# Clean build artifacts
clean:
	@echo "🧹 Cleaning build artifacts..."
	@cd go-project && make clean 2>/dev/null || true
	@cd atlas-service && rm -rf dist 2>/dev/null || true
	@cd react-frontend && rm -rf dist 2>/dev/null || true
	@rm -rf logs pids 2>/dev/null || true
	@echo "✅ Clean complete!"

# Install and start all services
all: install start
	@echo ""
	@echo "🎉 All services are running!"
	@echo ""
	@echo "Service URLs:"
	@echo "  Atlas Service: http://localhost:9875"
	@echo "  Go Backend:    http://localhost:9876"
	@echo "  Frontend:      http://localhost:5173"
