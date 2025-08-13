# EIC Project Demo - Makefile
# Common developer commands for building, testing, and deploying

.PHONY: help build test clean dev docker-build docker-push deploy-staging deploy-production

# Default target
help:
	@echo "EIC Project Demo - Available Commands:"
	@echo ""
	@echo "Development:"
	@echo "  dev                    - Start local development environment (docker-compose)"
	@echo "  dev-stop               - Stop local development environment"
	@echo "  run-order-service      - Run order service locally"
	@echo "  run-inventory-service  - Run inventory service locally"
	@echo "  run-payment-service    - Run payment service locally"
	@echo ""
	@echo "Building:"
	@echo "  build                  - Build all services"
	@echo "  build-order-service    - Build order service only"
	@echo "  build-inventory-service- Build inventory service only"
	@echo "  build-payment-service  - Build payment service only"
	@echo "  build-lambda           - Build Lambda function"
	@echo ""
	@echo "Testing:"
	@echo "  test                   - Run all unit tests"
	@echo "  test-integration       - Run integration tests"
	@echo "  test-coverage          - Run tests with coverage report"
	@echo "  test-load              - Run load tests"
	@echo ""
	@echo "Docker:"
	@echo "  docker-build           - Build all Docker images"
	@echo "  docker-push            - Push images to registry"
	@echo "  docker-clean           - Clean Docker images and containers"
	@echo ""
	@echo "Deployment:"
	@echo "  deploy-staging         - Deploy to staging EKS"
	@echo "  deploy-production      - Deploy to production EKS"
	@echo "  deploy-local           - Deploy to local Kubernetes (minikube)"
	@echo ""
	@echo "Utilities:"
	@echo "  lint                   - Run linter"
	@echo "  format                 - Format Go code"
	@echo "  clean                  - Clean build artifacts"
	@echo "  logs                   - View service logs"
	@echo "  scale                  - Scale services (e.g., make scale order-service=3)"

# Environment variables
export GOOS=linux
export GOARCH=amd64
export CGO_ENABLED=0

# Build variables
VERSION ?= $(shell git describe --tags --always --dirty)
REGISTRY ?= eic-project-demo
TAG ?= latest

# Service names
SERVICES := order-service inventory-service payment-service

# Development
dev:
	@echo "Starting local development environment..."
	docker-compose up -d
	@echo "Local environment started. Services available at:"
	@echo "  - Order Service: http://localhost:8080"
	@echo "  - Inventory Service: http://localhost:8081"
	@echo "  - Payment Service: http://localhost:8082"
	@echo "  - NATS: nats://localhost:4222"
	@echo "  - PostgreSQL: localhost:5432"

dev-stop:
	@echo "Stopping local development environment..."
	docker-compose down

# Run services locally
run-order-service:
	@echo "Running order service locally..."
	cd cmd/order-service && go run main.go

run-inventory-service:
	@echo "Running inventory service locally..."
	cd cmd/inventory-service && go run main.go

run-payment-service:
	@echo "Running payment service locally..."
	cd cmd/payment-service && go run main.go

# Building
build: build-order-service build-inventory-service build-payment-service build-lambda
	@echo "All services built successfully"

build-order-service:
	@echo "Building order service..."
	cd cmd/order-service && go build -ldflags="-X main.version=$(VERSION)" -o ../../bin/order-service

build-inventory-service:
	@echo "Building inventory service..."
	cd cmd/inventory-service && go build -ldflags="-X main.version=$(VERSION)" -o ../../bin/inventory-service

build-payment-service:
	@echo "Building payment service..."
	cd cmd/payment-service && go build -ldflags="-X main.version=$(VERSION)" -o ../../bin/payment-service

build-lambda:
	@echo "Building Lambda function..."
	cd cmd/notification-lambda && go build -ldflags="-X main.version=$(VERSION)" -o ../../bin/notification-lambda

# Testing
test:
	@echo "Running unit tests..."
	go test -v ./...

test-integration:
	@echo "Running integration tests..."
	go test -v -tags=integration ./...

test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-load:
	@echo "Running load tests..."
	cd tests/load && go run main.go

# Docker
docker-build: build
	@echo "Building Docker images..."
	docker build -t $(REGISTRY)/order-service:$(TAG) -f docker/order-service/Dockerfile .
	docker build -t $(REGISTRY)/inventory-service:$(TAG) -f docker/inventory-service/Dockerfile .
	docker build -t $(REGISTRY)/payment-service:$(TAG) -f docker/payment-service/Dockerfile .
	docker build -t $(REGISTRY)/notification-lambda:$(TAG) -f docker/notification-lambda/Dockerfile .

docker-push:
	@echo "Pushing Docker images to registry..."
	docker push $(REGISTRY)/order-service:$(TAG)
	docker push $(REGISTRY)/inventory-service:$(TAG)
	docker push $(REGISTRY)/payment-service:$(TAG)
	docker push $(REGISTRY)/notification-lambda:$(TAG)

docker-clean:
	@echo "Cleaning Docker images and containers..."
	docker system prune -f
	docker image prune -f

# Deployment
deploy-staging:
	@echo "Deploying to staging EKS..."
	kubectl config use-context staging
	kubectl apply -f deployments/staging/
	@echo "Staging deployment completed"

deploy-production:
	@echo "Deploying to production EKS..."
	kubectl config use-context production
	kubectl apply -f deployments/production/
	@echo "Production deployment completed"

deploy-local:
	@echo "Deploying to local Kubernetes..."
	kubectl apply -f deployments/local/
	@echo "Local deployment completed"

# Utilities
lint:
	@echo "Running linter..."
	golangci-lint run

format:
	@echo "Formatting Go code..."
	go fmt ./...
	goimports -w .

clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	go clean -cache -testcache

logs:
	@echo "Viewing service logs..."
	kubectl logs -f deployment/order-service
	kubectl logs -f deployment/inventory-service
	kubectl logs -f deployment/payment-service

scale:
	@if [ -z "$(SERVICE)" ] || [ -z "$(REPLICAS)" ]; then \
		echo "Usage: make scale SERVICE=<service-name> REPLICAS=<number>"; \
		echo "Example: make scale SERVICE=order-service REPLICAS=3"; \
		exit 1; \
	fi
	@echo "Scaling $(SERVICE) to $(REPLICAS) replicas..."
	kubectl scale deployment/$(SERVICE) --replicas=$(REPLICAS)

# Database utilities
db-migrate:
	@echo "Running database migrations..."
	cd scripts && go run migrate.go

db-seed:
	@echo "Seeding database with sample data..."
	cd scripts && go run seed.go

# AWS utilities
aws-configure:
	@echo "Configuring AWS credentials..."
	aws configure

eks-update-kubeconfig:
	@echo "Updating kubeconfig for EKS cluster..."
	aws eks update-kubeconfig --name eic-project-demo --region us-west-2

# Monitoring
monitor:
	@echo "Starting monitoring dashboard..."
	kubectl port-forward svc/prometheus 9090:9090 &
	kubectl port-forward svc/grafana 3000:3000 &
	@echo "Monitoring available at:"
	@echo "  - Prometheus: http://localhost:9090"
	@echo "  - Grafana: http://localhost:3000"

# Security
security-scan:
	@echo "Running security scan..."
	trivy image $(REGISTRY)/order-service:$(TAG)
	trivy image $(REGISTRY)/inventory-service:$(TAG)
	trivy image $(REGISTRY)/payment-service:$(TAG)
	trivy image $(REGISTRY)/notification-lambda:$(TAG)

# Helpers
check-deps:
	@echo "Checking dependencies..."
	go mod tidy
	go mod verify

install-tools:
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/cmd/goimports@latest
	go install github.com/securecodewarrior/gitleaks/v8/cmd/gitleaks@latest

# Create necessary directories
setup:
	@echo "Setting up project structure..."
	mkdir -p bin
	mkdir -p deployments/{local,staging,production}
	mkdir -p docker/{order-service,inventory-service,payment-service,notification-lambda}
	mkdir -p scripts
	mkdir -p tests/{unit,integration,load}
	@echo "Project structure created successfully"
