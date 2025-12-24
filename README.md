# SaleBuddy - Shopee Deal Watcher 🛍️

A production-ready Golang application that helps non-sale-hunters track Shopee products and get alerts when prices drop. Built with clean architecture principles and designed for portfolio demonstration.

## 🚀 Features

- **User Authentication**: JWT-based authentication with secure password hashing
- **Watchlist Management**: Track multiple products with ease
- **Automated Price Tracking**: Background workers check prices every 10 minutes
- **Smart Alerts**: Get notified when prices drop by a configurable percentage
- **Discord Notifications**: Optional Discord webhook integration for price drop alerts
- **RESTful API**: Well-documented API with Swagger/OpenAPI
- **Observability**: Structured logging, health checks, and Prometheus metrics
- **Containerized**: Docker Compose setup for easy deployment

## 📋 Tech Stack

- **Language**: Go 1.22+
- **Web Framework**: Gin
- **Database**: PostgreSQL
- **Cache/Queue**: Redis
- **Migrations**: golang-migrate
- **API Docs**: Swagger (swaggo)
- **Logging**: Zap (structured logging)
- **Metrics**: Prometheus
- **Containerization**: Docker & Docker Compose

## 🏗️ Architecture

```
salebuddy/
├── cmd/
│   ├── api/          # API server entry point
│   └── worker/       # Background worker entry point
├── internal/
│   ├── auth/         # Authentication (JWT, password hashing)
│   ├── config/       # Configuration management
│   ├── database/     # Database connection
│   ├── http/         # HTTP handlers and middleware
│   ├── jobs/         # Background jobs
│   ├── models/       # Data models
│   ├── notification/ # Notification services (Discord)
│   ├── provider/     # Price providers (Mock & Real Shopee)
│   ├── queue/        # Redis queue implementation
│   ├── repository/   # Data access layer
│   └── service/      # Business logic layer
├── migrations/       # Database migrations
├── docker/          # Docker configuration
└── docs/            # Generated Swagger docs
```

## 🚦 Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.22+ (for local development)
- Make (optional, for convenience commands)

### Running with Docker Compose (Recommended)

1. **Clone the repository**
   ```bash
   cd /Volumes/flash/sale-watchlist
   ```

2. **Copy environment file**
   ```bash
   cp .env.example .env
   # Edit .env if needed (optional Discord webhook URL)
   ```

3. **Start all services**
   ```bash
   docker-compose up -d
   ```

   This will start:
   - PostgreSQL database (port 5432)
   - Redis (port 6379)
   - API server (port 8080)
   - Background worker

4. **Check service health**
   ```bash
   curl http://localhost:8080/healthz
   curl http://localhost:8080/readyz
   ```

5. **View API documentation**
   Open http://localhost:8080/swagger/index.html in your browser

### Running Locally (Development)

1. **Install dependencies**
   ```bash
   make install
   ```

2. **Start infrastructure (PostgreSQL + Redis)**
   ```bash
   docker-compose up -d postgres redis
   ```

3. **Setup environment**
   ```bash
   cp .env.example .env
   # Update DATABASE_URL and REDIS_URL if needed
   ```

4. **Run migrations**
   ```bash
   make migrate-up
   ```

5. **Generate Swagger docs**
   ```bash
   make swagger
   ```

6. **Run API server** (in one terminal)
   ```bash
   make run-api
   ```

7. **Run worker** (in another terminal)
   ```bash
   make run-worker
   ```

## 📚 API Usage Examples

### 1. Register a new user

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "securepassword123"
  }'
```

Response:
```json
{
  "user": {
    "id": 1,
    "email": "user@example.com",
    "created_at": "2024-01-01T00:00:00Z"
  },
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### 2. Login

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "securepassword123"
  }'
```

### 3. Add product to watchlist

```bash
TOKEN="your-jwt-token-here"

curl -X POST http://localhost:8080/watchlist \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "product_key": "shopee-product-12345",
    "title": "iPhone 15 Pro Max",
    "url": "https://shopee.com/product/12345",
    "current_price": 1299.99
  }'
```

### 4. Get your watchlist

```bash
curl -X GET http://localhost:8080/watchlist \
  -H "Authorization: Bearer $TOKEN"
```

### 5. Get price drop alerts

```bash
curl -X GET http://localhost:8080/alerts \
  -H "Authorization: Bearer $TOKEN"
```

### 6. Manually trigger price check

```bash
curl -X POST http://localhost:8080/jobs/run-price-check \
  -H "Authorization: Bearer $TOKEN"
```

### 7. Delete watchlist item

```bash
curl -X DELETE http://localhost:8080/watchlist/1 \
  -H "Authorization: Bearer $TOKEN"
```

## 🧪 Testing

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# View coverage report
open coverage.html
```

## 🔧 Configuration

All configuration is done via environment variables. See `.env.example` for all available options:

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | API server port | `8080` |
| `DATABASE_URL` | PostgreSQL connection string | Required |
| `REDIS_URL` | Redis connection string | `redis://localhost:6379/0` |
| `JWT_SECRET` | Secret key for JWT signing | Required |
| `PRICE_DROP_PERCENT` | Minimum price drop % to trigger alert | `10` |
| `CHECK_INTERVAL` | How often to check prices | `10m` |
| `WORKER_CONCURRENCY` | Number of concurrent workers | `5` |
| `DISCORD_WEBHOOK_URL` | Discord webhook for notifications | Optional |

## 📊 Monitoring

- **Health Check**: `GET /healthz` - Liveness probe
- **Readiness Check**: `GET /readyz` - Readiness probe (checks DB & Redis)
- **Metrics**: `GET /metrics` - Prometheus metrics endpoint

## 🛠️ Development Commands

```bash
make help              # Show all available commands
make install           # Install dependencies
make build             # Build binaries
make run-api           # Run API server
make run-worker        # Run background worker
make test              # Run tests
make test-coverage     # Run tests with coverage
make lint              # Run linter
make fmt               # Format code
make swagger           # Generate Swagger docs
make migrate-up        # Run migrations
make migrate-down      # Rollback migrations
make migrate-create    # Create new migration
make docker-up         # Start Docker services
make docker-down       # Stop Docker services
make docker-logs       # View Docker logs
make clean             # Clean build artifacts
```

## 🎯 Demo Workflow

1. **Start the application**
   ```bash
   docker-compose up -d
   ```

2. **Register and login**
   - Use the curl examples above or Swagger UI

3. **Add products to watchlist**
   - Add a few products with different product keys

4. **Trigger manual price check**
   ```bash
   curl -X POST http://localhost:8080/jobs/run-price-check \
     -H "Authorization: Bearer $TOKEN"
   ```

5. **Check for alerts**
   - The mock provider simulates price changes deterministically
   - Check `/alerts` endpoint to see price drop notifications

6. **View logs**
   ```bash
   docker-compose logs -f worker
   ```

## 🔮 Future Enhancements

The `RealShopeeProvider` is scaffolded but not implemented. To integrate with real Shopee data:

1. Implement web scraping or find a Shopee API
2. Update `internal/provider/real_shopee.go`
3. Handle rate limiting and anti-scraping measures
4. Add proxy support if needed
5. Update configuration to switch between mock and real provider

## 📝 Database Schema

### Users
- `id` - Primary key
- `email` - Unique email address
- `password_hash` - Bcrypt hashed password
- `created_at`, `updated_at` - Timestamps

### Watchlist Items
- `id` - Primary key
- `user_id` - Foreign key to users
- `product_key` - Unique product identifier
- `title` - Product name
- `url` - Product URL
- `last_price`, `current_price` - Price tracking
- `last_checked_at` - Last price check timestamp

### Alerts
- `id` - Primary key
- `user_id` - Foreign key to users
- `watchlist_item_id` - Foreign key to watchlist items
- `old_price`, `new_price` - Price change details
- `percent_drop` - Percentage of price drop
- `triggered_at` - When alert was created
- `notified` - Whether notification was sent

## 🤝 Contributing

This is a portfolio project, but suggestions and improvements are welcome!

## 📄 License

MIT License - feel free to use this project for learning or as a portfolio piece.

## 👨‍💻 Author

Built as a demonstration of clean architecture, background job processing, and production-ready Go applications.

---

**Note**: This MVP uses a mock Shopee provider for demonstration purposes. The application is fully functional and can be deployed, but real Shopee integration requires implementing the `RealShopeeProvider`.
