# F1 Dashboard Backend Makefile

.PHONY: build run test clean migrate-up migrate-down migrate-status

# Build the application
build:
	go build -o bin/server cmd/server/main.go

# Run the application
run:
	go run cmd/server/main.go

# Run tests
test:
	go test ./...

# Clean build artifacts
clean:
	rm -rf bin/

# Database migration commands
migrate-up:
	go run cmd/migrate/main.go -action=up

migrate-down:
	go run cmd/migrate/main.go -action=down

migrate-status:
	go run cmd/migrate/main.go -action=status

# Install dependencies
deps:
	go mod download
	go mod tidy

# Run the server with hot reload (requires air)
dev:
	air

# Build and run Docker container
docker-build:
	docker build -t f1-dashboard-backend .

docker-run:
	docker run -p 8080:8080 f1-dashboard-backend
