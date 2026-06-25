# ============================================================
# NRS Email Service — Developer Makefile
# ============================================================
#
# Common workflows
# ──────────────────────────────────────────────────
#  make infra-up      Start Postgres / Redis / RabbitMQ / MinIO
#  make infra-down    Stop infrastructure containers
#  make infra-reset   Stop + wipe all data volumes (fresh start)
#  make use-local     Activate local .env  (app on host machine)
#  make use-docker    Activate docker .env (app inside compose)
#  make migrate       Run schema migrations + seed (once, before run/worker)
#  make run           Run the API server (requires infra-up + migrate first)
#  make worker        Run the SMTP worker (requires infra-up + migrate first)
#  make build         Compile all three binaries (api, worker, migrator)
#  make tidy          go mod tidy
#  make health        Ping the API health endpoint
#  make status        Show which containers are running
# ──────────────────────────────────────────────────

INFRA_COMPOSE = docker-compose -f docker-compose.infra.yml
FULL_COMPOSE  = docker-compose -f docker-compose.yml

.PHONY: infra-up infra-down infra-reset infra-logs \
        use-local use-docker \
        run worker migrate build tidy health status \
        pg-shell redis-cli rabbit-ui minio-ui

# ── Infrastructure (local dev) ────────────────────────────────
infra-up:
	@echo "► Starting infrastructure containers..."
	$(INFRA_COMPOSE) up -d
	@echo "✓ Infrastructure is up."
	@echo "  PostgreSQL  → localhost:5432"
	@echo "  Redis       → localhost:6379"
	@echo "  RabbitMQ   → localhost:5672  (UI: http://localhost:15672)"
	@echo "  MinIO       → localhost:9000  (UI: http://localhost:9001)"

infra-down:
	@echo "► Stopping infrastructure containers..."
	$(INFRA_COMPOSE) down
	@echo "✓ Infrastructure stopped."

infra-reset:
	@echo "► Wiping infrastructure containers and volumes..."
	$(INFRA_COMPOSE) down -v
	@echo "✓ All data volumes deleted. Run 'make infra-up' to start fresh."

infra-logs:
	$(INFRA_COMPOSE) logs -f

# ── Full docker-compose (app + infra) ────────────────────────
docker-up:
	$(FULL_COMPOSE) up -d --build

docker-down:
	$(FULL_COMPOSE) down

docker-logs:
	$(FULL_COMPOSE) logs -f app worker

# ── .env management ───────────────────────────────────────────
use-local:
	@cp .env.local .env
	@echo "✓ Using .env.local  (Go app runs on host, infra in Docker)"

use-docker:
	@cp .env.docker .env
	@echo "✓ Using .env.docker (everything in Docker Compose)"

# ── Run locally ───────────────────────────────────────────────
# The Go module lives under backend/, but the binary must run from the repo root
# so that ./.env (godotenv) and ./frontend (app.Static) resolve. So we build into
# the root-level bin/ and exec from there, rather than `go run` inside backend/.
run:
	@test -f .env || (echo "✗ No .env found. Run 'make use-local' first." && exit 1)
	cd backend && go build -o "$(CURDIR)/bin/api" ./runtime/api
	./bin/api

worker:
	@test -f .env || (echo "✗ No .env found. Run 'make use-local' first." && exit 1)
	cd backend && go build -o "$(CURDIR)/bin/worker" ./runtime/worker
	./bin/worker

# ── Migrate ───────────────────────────────────────────────────
# One-shot schema runtime: AutoMigrate + (SEED_DATA=true) seed, then exits. Run
# once against a fresh database before `make run` / `make worker`. Idempotent.
migrate:
	@test -f .env || (echo "✗ No .env found. Run 'make use-local' first." && exit 1)
	cd backend && go build -o "$(CURDIR)/bin/migrator" ./runtime/migrator
	./bin/migrator

# ── Build ─────────────────────────────────────────────────────
build:
	cd backend && go build -o "$(CURDIR)/bin/api"      ./runtime/api
	cd backend && go build -o "$(CURDIR)/bin/worker"   ./runtime/worker
	cd backend && go build -o "$(CURDIR)/bin/migrator" ./runtime/migrator
	@echo "✓ Binaries: bin/api  bin/worker  bin/migrator"

tidy:
	cd backend && go mod tidy

# ── Dev helpers ───────────────────────────────────────────────
health:
	@curl -sf http://localhost:9080/api/v1/health | python3 -m json.tool || \
	  echo "✗ Server not responding at localhost:9080"

status:
	@echo "── Running containers ──────────────────────────"
	@docker ps --filter "name=nrs-" --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"

pg-shell:
	docker exec -it nrs-postgres-local psql -U nrs_user -d nrs_email_service

redis-cli:
	docker exec -it nrs-redis-local redis-cli -a RedisPassword123!

rabbit-ui:
	@echo "Opening RabbitMQ management UI..."
	@open http://localhost:15672 2>/dev/null || xdg-open http://localhost:15672 2>/dev/null || \
	  echo "Visit: http://localhost:15672  (nrs_user / RabbitPassword123!)"

minio-ui:
	@echo "Opening MinIO console..."
	@open http://localhost:9001 2>/dev/null || xdg-open http://localhost:9001 2>/dev/null || \
	  echo "Visit: http://localhost:9001  (minioadmin / MinioPassword123!)"
