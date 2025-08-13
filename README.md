# EIC Project Demo - Order Processing System

A production-quality microservices architecture demonstrating Go expertise, event-driven design, and AWS integration.

## 🏗️ Architecture Overview

### System Components
- **Order Service**: REST API for order management with PostgreSQL storage
- **Inventory Service**: Inventory management with event-driven updates
- **Payment Service**: Payment processing with mock payment gateway
- **Notification Service**: AWS Lambda for email notifications
- **Event Bus**: NATS for inter-service communication
- **Storage**: PostgreSQL (RDS) + S3 for object storage

### Architecture Diagram

```mermaid
graph TB
    Client[Client] --> OrderService[Order Service]
    OrderService --> DB[(PostgreSQL/RDS)]
    OrderService --> S3[(S3 Storage)]
    OrderService --> NATS[NATS Event Bus]
    
    NATS --> InventoryService[Inventory Service]
    NATS --> PaymentService[Payment Service]
    
    InventoryService --> DB
    PaymentService --> DB
    
    PaymentService --> Lambda[Notification Lambda]
    Lambda --> S3
    
    subgraph AWS
        DB
        S3
        Lambda
        EKS[EKS Cluster]
    end
    
    subgraph Services
        OrderService
        InventoryService
        PaymentService
    end
```

### Order Processing Flow

```mermaid
sequenceDiagram
    participant Client
    participant OrderService
    participant DB
    participant NATS
    participant InventoryService
    participant PaymentService
    participant Lambda
    
    Client->>OrderService: POST /orders
    OrderService->>DB: Store Order
    OrderService->>S3: Store Order Documents
    OrderService->>NATS: Publish OrderCreated
    OrderService->>Client: Order Confirmation
    
    NATS->>InventoryService: OrderCreated Event
    InventoryService->>DB: Update Inventory
    InventoryService->>NATS: Publish InventoryUpdated
    
    NATS->>PaymentService: OrderCreated Event
    PaymentService->>DB: Process Payment
    PaymentService->>NATS: Publish PaymentProcessed
    
    NATS->>Lambda: PaymentProcessed Event
    Lambda->>S3: Generate Invoice
    Lambda->>Client: Send Confirmation Email
```

## 🚀 Quick Start

### Prerequisites
- Go 1.21+
- Docker & Docker Compose
- AWS CLI configured
- kubectl (for EKS deployment)

### Local Development

1. **Clone and setup**
   ```bash
   git clone <repository>
   cd eic-project-demo
   cp .env.example .env
   # Edit .env with your local settings
   ```

2. **Start local services**
   ```bash
   make dev
   # or manually:
   docker-compose up -d
   ```

3. **Run services locally**
   ```bash
   make run-order-service
   make run-inventory-service
   make run-payment-service
   ```

4. **Test the system**
   ```bash
   make test
   make test-integration
   
   # Test order creation
   curl -X POST http://localhost:8080/api/v1/orders \
     -H "Content-Type: application/json" \
     -d '{"customer_id":"123","items":[{"product_id":"prod1","quantity":2}]}'
   ```

## 🏗️ Project Structure

```
├── cmd/                    # Service entry points
│   ├── order-service/
│   ├── inventory-service/
│   ├── payment-service/
│   └── notification-lambda/
├── internal/              # Private application code
│   ├── models/           # Data models
│   ├── handlers/         # HTTP handlers
│   ├── services/         # Business logic
│   ├── repository/       # Data access layer
│   └── events/           # Event definitions
├── pkg/                  # Public packages
│   ├── database/         # Database utilities
│   ├── events/           # Event bus utilities
│   ├── auth/             # Authentication utilities
│   └── aws/              # AWS utilities
├── deployments/          # Kubernetes manifests
├── docker/               # Dockerfiles
├── scripts/              # Deployment scripts
├── .github/              # GitHub Actions
└── docs/                 # Documentation
```

## 🧪 Testing

```bash
# Unit tests
make test

# Integration tests
make test-integration

# Test coverage
make test-coverage

# Load testing
make load-test
```

## 🐳 Docker

```bash
# Build all images
make docker-build

# Run locally with docker-compose
make dev

# Push to registry
make docker-push
```

## ☸️ Kubernetes Deployment

### Prerequisites
- EKS cluster running
- AWS credentials configured
- kubectl configured for your cluster

### Deploy to EKS
```bash
# Deploy to staging
make deploy-staging

# Deploy to production
make deploy-production

# View logs
make logs

# Scale services
make scale order-service=3
```

## 🔧 Configuration

Environment variables are managed through `.env` files:

- `.env.example` - Template with all required variables
- `.env.local` - Local development overrides
- `.env.staging` - Staging environment
- `.env.production` - Production environment

Key configuration areas:
- Database connections
- NATS configuration
- AWS credentials and regions
- Service ports and timeouts
- JWT secrets

## 🔒 Security Features

- JWT-based authentication between services
- mTLS support for service-to-service communication
- Environment-based secret management
- Input validation and sanitization
- Rate limiting and request throttling
- CORS configuration

## 📊 Monitoring & Observability

- Structured logging with correlation IDs
- Metrics collection (Prometheus format)
- Distributed tracing support
- Health check endpoints
- Graceful shutdown handling

## 🚀 CI/CD Pipeline

GitHub Actions workflow:
1. **Build**: Compile all services
2. **Test**: Run unit and integration tests
3. **Security**: Vulnerability scanning
4. **Build Images**: Create Docker images
5. **Deploy**: Deploy to staging/production EKS

## 📈 Scaling & Resilience

- Horizontal pod autoscaling
- Circuit breaker pattern for external calls
- Retry mechanisms with exponential backoff
- Dead letter queues for failed events
- Graceful degradation

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📄 License

MIT License - see LICENSE file for details

## 🆘 Support

For questions or issues:
- Create an issue in the repository
- Check the troubleshooting guide in `/docs`
- Review the architecture documentation
