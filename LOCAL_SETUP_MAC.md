# NRS Email Service v3 — Local Mac Setup Guide

## Prerequisites

You need **Homebrew** installed. If not: `/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"`

You need **Go 1.23+** installed. Check: `go version`

---

## Step 1 — Install Infrastructure Services

```bash
# Install all four services via Homebrew
brew install postgresql@18 redis rabbitmq minio/stable/minio

# Start them as background services (auto-start on boot)
brew services start postgresql@18
brew services start redis
brew services start rabbitmq
```

### PostgreSQL Setup

```bash
# Create the database and user
# (Homebrew PostgreSQL runs as your macOS user by default)
psql postgres -c "CREATE USER nrs_user WITH PASSWORD 'StrongPassword123!' CREATEDB;"
psql postgres -c "CREATE DATABASE nrs_email_service OWNER nrs_user;"
psql postgres -c "GRANT ALL PRIVILEGES ON DATABASE nrs_email_service TO nrs_user;"

# Verify it works
psql -U nrs_user -d nrs_email_service -c "SELECT 1;"
```

### Redis Setup

Redis via Homebrew runs on port 6379 with no password by default.
For local dev, we'll skip the password requirement.

Edit `.env.local` and **set `REDIS_PASSWORD=` to empty** (or configure Redis to require one):

```bash
# Option A: No password (easiest for local dev)
# In .env.local, change:
#   REDIS_PASSWORD=
# Then test:
redis-cli ping    # Should print PONG

# Option B: Set a password in Redis
# Edit /opt/homebrew/etc/redis.conf (or /usr/local/etc/redis.conf)
# Uncomment: requirepass RedisPassword123!
# Then restart: brew services restart redis
# Test: redis-cli -a 'RedisPassword123!' ping
```

### RabbitMQ Setup

```bash
# RabbitMQ runs on port 5672, management UI on 15672
# Default credentials: guest/guest (local only)

# Enable management plugin (web UI)
rabbitmq-plugins enable rabbitmq_management

# Create our user and vhost
rabbitmqctl add_user nrs_user 'RabbitPassword123!'
rabbitmqctl set_user_tags nrs_user administrator
rabbitmqctl set_permissions -p / nrs_user ".*" ".*" ".*"

# Verify
# Visit http://localhost:15672 and log in with nrs_user / RabbitPassword123!
```

### MinIO Setup

```bash
# Start MinIO manually (it doesn't run as a brew service by default)
# Create a data directory first
mkdir -p ~/minio-data

# Run MinIO (leave this terminal open, or background it)
MINIO_ROOT_USER=minioadmin MINIO_ROOT_PASSWORD='MinioPassword123!' \
  minio server ~/minio-data --console-address ":9001"

# In a new terminal, create the bucket
# Install mc (MinIO client) if not present:
brew install minio/stable/mc

mc alias set local http://localhost:9000 minioadmin 'MinioPassword123!'
mc mb local/nrs-attachments
mc ls local    # Should show nrs-attachments
```

### Verify Everything Is Running

```bash
# Check all services
echo "--- PostgreSQL ---"
pg_isready && echo "OK" || echo "FAILED"

echo "--- Redis ---"
redis-cli ping

echo "--- RabbitMQ ---"
rabbitmqctl status | head -3

echo "--- MinIO ---"
curl -sf http://localhost:9000/minio/health/live && echo "OK" || echo "NOT RUNNING (start it manually)"
```

---

## Step 2 — Configure the App

```bash
cd /path/to/email-service-v3

# Copy the local env file
cp .env.local .env
```

**Edit `.env`** — adjust these if your local setup differs:

```dotenv
# If you skipped the Redis password:
REDIS_PASSWORD=

# If Homebrew Postgres runs on a different port:
PG_PORT=5432

# MinIO — should match what you started above
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=MinioPassword123!
```

---

## Step 3 — Run the App

**First, initialize the schema (run once against a fresh database).** The API and
worker no longer migrate on startup — schema DDL + seed live in a dedicated
one-shot migrator runtime:

```bash
cd /path/to/email-service-v3
make migrate        # builds backend/ → ./bin/migrator, runs AutoMigrate + (SEED_DATA) seed, then exits
```

It is idempotent — safe to re-run any time (AutoMigrate and the seed both no-op
once applied). Then start the two long-running processes:

```bash
# Terminal 1: Run the API server
cd /path/to/email-service-v3
make run            # builds the backend/ module → ./bin/api and runs it from the repo root

# You should see:
#   NRS Email Service v3 ready  port=9080
#   Server starting  addr=0.0.0.0:9080
```

```bash
# Terminal 2: Run the SMTP worker
cd /path/to/email-service-v3
make worker         # builds the backend/ module → ./bin/worker and runs it from the repo root

# You should see:
#   smtp worker started  workers=8  rate_limit_per_min=80
```

---

## Step 4 — Open in Browser

Go to **http://localhost:9080**

This loads the dashboard. The frontend will call `/api/v1/auth/sso/initiate`
which redirects through the SSO callback flow and lands you back on the
dashboard with tokens.

If you see a blank page or 404, make sure the repo-root `frontend/` directory
exists with all the HTML/CSS/JS files in the right subfolders:

```
frontend/
├── globals/         ← shared CSS, JS, assets (authnav, global.js, etc.)
├── login/           ← index.html + js/
├── dashboard/       ← index.html + js/ + css/
├── email-addresses/ ← index.html + js/ + css/
├── send-email/      ← index.html + js/ + css/
├── past-emails/     ← index.html + js/ + css/
├── saved-templates/ ← index.html + js/ + css/
├── profile/         ← index.html + js/ + css/
├── home/            ← index.html
└── contact/         ← index.html
```

---

## Step 5 — Test the Full Flow

1. **Login** — Click "Continue with SSO" → auto-redirects with dummy tokens
2. **Dashboard** — Should show metrics, sender addresses, event logs
3. **Email Addresses** — Click "+ Add Address" → enter SMTP credentials → tests connection
4. **Send Email** — Select sender → add recipients → compose → dispatch → watch SSE progress
5. **Past Emails** — Should show delivery logs with filtering
6. **Profile** — Edit rank/unit, invite users, delete account

---

## Troubleshooting

| Symptom | Fix |
|---------|-----|
| `Redis connect failed` | Check `brew services list` — is redis running? Check password in .env |
| `Postgres connect failed` | Run `pg_isready`. Check PG_USER/PG_PASSWORD match what you created |
| `RabbitMQ connect failed` | Run `rabbitmqctl status`. Check RABBITMQ_USER/RABBITMQ_PASSWORD |
| `MinIO connect failed` | MinIO doesn't auto-start — run it manually (see Step 1) |
| `SMTP test fails` | This is expected if you haven't configured real SMTP creds yet. Worker uses MockSend. |
| Blank page at `/` | frontend/ directory missing. Copy your frontend files there. |
| `migration failed` | Check PG_DB_NAME exists: `psql -U nrs_user -d nrs_email_service -c '\dt'` |

---

## Stopping Everything

```bash
brew services stop postgresql@18
brew services stop redis
brew services stop rabbitmq
# MinIO: Ctrl+C the terminal where it's running

# Or stop all Homebrew services at once:
brew services stop --all
```
























///////////


# Install everything
brew install postgresql@18 redis rabbitmq minio/stable/minio

# Start Postgres + Redis + RabbitMQ as background services
brew services start postgresql@18
brew services start redis
brew services start rabbitmq




psql postgres -c "CREATE USER nrs_user WITH PASSWORD 'StrongPassword123!' CREATEDB;"
psql postgres -c "CREATE DATABASE nrs_email_service OWNER nrs_user;"





rabbitmq-plugins enable rabbitmq_management
rabbitmqctl add_user nrs_user 'RabbitPassword123!'
rabbitmqctl set_user_tags nrs_user administrator
rabbitmqctl set_permissions -p / nrs_user ".*" ".*" ".*"





# Terminal 1 (leave running):
mkdir -p ~/minio-data
MINIO_ROOT_USER=minioadmin MINIO_ROOT_PASSWORD='MinioPassword123!' \
  minio server ~/minio-data --console-address ":9001"

# Terminal 2:
brew install minio/stable/mc
mc alias set local http://localhost:9000 minioadmin 'MinioPassword123!'
mc mb local/nrs-attachments



cd email-service-v3
cp .env.local .env

# Edit .env — if Homebrew Redis has no password (default), set:
#   REDIS_PASSWORD=
# Everything else should work with defaults.

# Terminal A — API server:
make run

# Terminal B — SMTP worker:
make worker





psql postgres -c "CREATE USER nrs_user WITH PASSWORD 'StrongPassword123!' CREATEDB;"
psql postgres -c "CREATE DATABASE nrs_email_service OWNER nrs_user;"
psql postgres -c "GRANT ALL PRIVILEGES ON DATABASE nrs_email_service TO nrs_user;"




//////////
