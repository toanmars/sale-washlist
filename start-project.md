You are a senior backend engineer. Generate a complete MVP codebase for a Golang side project named "SaleBuddy" (Shopee deal watcher) that helps non-sale-hunters track products and get alerts when price drops.

TECH STACK & REQUIREMENTS
- Language: Go (1.22+)
- Web framework: Gin (or Chi) + standard net/http
- Database: PostgreSQL
- Cache/Queue: Redis (use as job queue + rate limiting) 
- Migrations: golang-migrate (or goose)
- API docs: Swagger/OpenAPI (swaggo or generated openapi.yaml)
- Observability: structured logging (zap or slog), basic Prometheus metrics endpoint (/metrics), health endpoints (/healthz, /readyz)
- Docker: docker-compose for app + postgres + redis, with dev-friendly defaults
- Project structure: clean architecture style (cmd/, internal/, pkg/) with clear separation: handlers, services, repositories, models, jobs, config.
- Provide Makefile tasks: run, test, lint, migrate-up/down, swagger, docker-up/down.
- Include unit tests for service layer and repository (using testcontainers-go or a lightweight approach with a dockerized Postgres in CI; if too heavy, include repository tests with a local postgres and clear instructions).

MVP FUNCTIONAL SCOPE
1) Watchlist:
- User can create an account (email + password) OR use a simple API key auth for MVP (choose one and implement fully).
- User can add a product to watchlist by URL (Shopee URL) or by product_id + shop_id.
- Store: title, url, current_price, last_seen_price, last_checked_at.

2) Price tracking job:
- A background worker runs every 10 minutes (cron) to check prices of watched products.
- Use Redis queue: enqueue product check jobs, worker consumes with concurrency (e.g., 5 workers).
- Implement a "PriceProvider" interface:
  - For MVP, implement MockShopeeProvider that simulates price changes deterministically (so demo is stable).
  - Also scaffold RealShopeeProvider with TODO, but do NOT rely on external scraping to make the MVP runnable.
- On price drop beyond a configurable threshold (e.g., >= 10% or absolute drop), create an alert record.

3) Alerts:
- API endpoint to list alerts: price drop, previous price, new price, triggered_at.
- Notification for MVP: send to a Discord webhook OR just log to console (choose Discord webhook and make it optional via env var).

4) API Endpoints (REST):
- POST /auth/register (or /apikey) and POST /auth/login if using password auth
- POST /watchlist (add product)
- GET /watchlist
- DELETE /watchlist/:id
- GET /alerts
- POST /jobs/run-price-check (manual trigger for demo)

DATA MODEL (propose and implement)
- users(id, email, password_hash, created_at)
- watchlist_items(id, user_id, product_key, title, url, last_price, current_price, last_checked_at, created_at)
- alerts(id, user_id, watchlist_item_id, old_price, new_price, percent_drop, triggered_at)

CONFIG
- Use env vars with sane defaults:
  - PORT=8080
  - DATABASE_URL
  - REDIS_URL
  - PRICE_DROP_PERCENT=10
  - CHECK_INTERVAL=10m
  - DISCORD_WEBHOOK_URL= (optional)
- Provide sample .env.example

DELIVERABLES
- Output the full repository file tree and contents for all key files:
  - go.mod, cmd/api/main.go, cmd/worker/main.go
  - internal/config, internal/http handlers/middlewares, internal/service, internal/repo, internal/jobs, internal/provider
  - migrations SQL
  - docker/Dockerfile (multi-stage)
  - docker-compose.yml
  - Makefile
  - README.md (how to run locally, how to demo portfolio, curl examples)
- Ensure "docker compose up" works and the app starts with migrations applied automatically (entrypoint or make target).
- Include graceful shutdown, context cancellation, and basic request validation.
- Add OpenAPI/Swagger docs generation instructions.

IMPORTANT
- The code must compile and run locally with docker compose without any external dependencies or scraping.
- Use clear comments and TODOs only for the real Shopee integration; MVP must be demoable.
- Keep it pragmatic: not overly complex, but professional-quality portfolio-ready.

Now generate the codebase.
