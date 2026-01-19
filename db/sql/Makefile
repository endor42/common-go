.PHONY: test test-unit test-integration docker-up docker-down docker-clean help

# Default target
help:
	@echo "Available targets:"
	@echo "  test              - Run all tests (unit + integration)"
	@echo "  test-unit         - Run unit tests only (same as 'go test -v')"
	@echo "  test-integration  - Run integration tests (requires Docker)"
	@echo "  docker-up         - Start Docker containers"
	@echo "  docker-down       - Stop Docker containers"
	@echo "  docker-clean      - Stop and remove Docker containers and volumes"
	@echo "  coverage          - Generate test coverage report"
	@echo ""
	@echo "Note: Integration tests are excluded from CI/CD by default."
	@echo "      They require the -tags=integration flag to run."

# Run all tests
test: test-unit test-integration

# Run unit tests only
test-unit:
	@echo "Running unit tests..."
	go test -v -cover

# Run integration tests
test-integration: docker-up
	@echo "Waiting for databases to be ready..."
	@sleep 5
	@echo "Running integration tests..."
	go test -v -tags=integration -count=1
	@$(MAKE) docker-down

# Start Docker containers
docker-up:
	@echo "Starting Docker containers..."
	docker-compose up -d
	@echo "Waiting for databases to be healthy..."
	@sleep 10

# Stop Docker containers
docker-down:
	@echo "Stopping Docker containers..."
	docker-compose down

# Clean up Docker containers and volumes
docker-clean:
	@echo "Cleaning up Docker containers and volumes..."
	docker-compose down -v
	docker rm -f sql_test_mysql sql_test_postgres 2>/dev/null || true

# Generate coverage report
coverage:
	@echo "Generating coverage report..."
	go test -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

