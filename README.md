# iBuddy

![CI](https://github.com/mmurata22/iBuddy/actions/workflows/ci.yml/badge.svg)

iBuddy pairs international travelers with verified American locals — skip the tourist traps, discover authentic city secrets, make a lifelong friend. This repo is the backend API: a Go service with JWT auth, a first-pass interest/city/language matching algorithm, Redis-backed caching and rate limiting, and a MySQL-compatible (TiDB Serverless) data layer, entirely deployable on free-tier infrastructure.

## Architecture

```
                    +--------+
                    | Client |
                    +---+----+
                        |
              +---------+---------+
              | local             | prod
              v                   v
      +---------------+    +----------------+
      |   nginx :80   |    |  Render edge   |
      +-------+-------+    +--------+-------+
              |                     |
              +----------+----------+
                         |
                         v
             +--------------------+
             |  iBuddy API (Go)   |
             +---------+----------+
                       |
              +--------+----------+
              v                   v
      +----------------+    +----------------+
      |      TiDB       |    |     Redis      |
      +----------------+    +----------------+
```

nginx (local only, docker-compose) and Render's edge (production) are alternate front doors for the same API — never both at once. TiDB Serverless holds `users`, `profiles`, `itineraries`, etc.; Redis is Upstash in prod and the local compose service in dev.

**Data flow:**
- Every request hits nginx (local) or Render's own edge (prod) — nginx exists purely to demonstrate a reverse-proxy config locally; Render already terminates TLS and load-balances, so it's deliberately dropped at that layer rather than run redundantly inside the deploy (see [Known limitations](#known-limitations--tradeoffs)).
- The API is a single Go binary (`cmd/api`) — no framework, stdlib `net/http` with Go 1.22+'s method+path routing.
- Reads/writes to **TiDB Serverless** go through `database/sql` + `go-sql-driver/mysql`; schema is versioned via `golang-migrate` (`db/migrations`).
- **Redis** serves two purposes, both behind a `Cache`/`Limiter` interface so either can be swapped for an in-memory fake in tests: caching `GET /matches/suggestions` results per user for 5 minutes (invalidated on profile edits), and sliding-window rate-limiting `POST /auth/login` (5 attempts / 15 min / IP, enforced atomically via a Lua script).

## Endpoints

| Method | Path | Auth | Notes |
|---|---|---|---|
| `GET` | `/healthz` | – | liveness |
| `GET` | `/readyz` | – | readiness (pings DB) |
| `POST` | `/auth/signup` | – | bcrypt-hashed password, issues JWT |
| `POST` | `/auth/login` | – | rate-limited 5/15min/IP |
| `GET` | `/auth/me` | ✓ | |
| `PUT` | `/me/profile` | ✓ | bio, city, languages, interests |
| `POST` | `/itineraries` | ✓ (local role) | |
| `GET` | `/itineraries/{id}` | – | |
| `GET` | `/itineraries?city=X` | – | published only |
| `GET` | `/matches/suggestions?limit=N` | ✓ | scored + cached |

## Stack, and why

| Piece | Choice | Why this, on a free-tier budget |
|---|---|---|
| Language/framework | Go, stdlib `net/http` | No router dependency needed since Go 1.22; keeps the container tiny and the free-tier cold start fast |
| Database | TiDB Serverless | MySQL wire-compatible (works with the standard Go driver as-is), generous free tier, zero server management |
| Cache / rate limit | Upstash Redis | Serverless, pay-per-request pricing fits bursty/low demo traffic better than a provisioned instance |
| Hosting | Render (Docker Web Service) | Free HTTPS + git-based deploys with no infra to manage; the tradeoff is cold starts (see below) |
| Auth | JWT (HS256, short-lived) + bcrypt | Stateless — no session store needed, so Redis budget goes entirely to caching/rate-limiting instead |
| Migrations | golang-migrate | Plain versioned SQL, up/down pairs, same tool works against TiDB and the MySQL used in integration tests |
| Reverse proxy | nginx (local only) | Demonstrates the config without duplicating what Render's edge already does in prod |

## Running locally

```bash
cp .env.example .env
# fill in DATABASE_URL (a real TiDB Serverless instance - see comments in .env.example)
# and JWT_SECRET (openssl rand -hex 32); REDIS_URL can stay pointed at the local compose service

docker compose up --build
```

This starts three containers: `api` (Go), `redis` (local, dev-only stand-in for Upstash), and `nginx` (reverse proxy on `:80`). The API itself isn't published directly — everything goes through nginx:

```bash
curl http://localhost/healthz
```

Apply migrations (needs the [golang-migrate CLI](https://github.com/golang-migrate/migrate) and `DATABASE_URL` exported):

```bash
make migrate-up
```

Running without Docker: `make run` (needs Go 1.25+, and the same env vars available directly or via `.env`).

## Tests

```bash
go test ./... -cover              # fast suite - no Docker required
go test -tags=integration ./...   # spins up a real ephemeral MySQL container per test (needs Docker)
```

Three layers, deliberately separated:
- **Pure logic** — the matching scorer (`internal/matching`, 100% covered), JWT/bcrypt (`internal/auth`), config parsing. No I/O, plain table-driven tests with testify.
- **HTTP handlers** — `httptest` against every handler, with services mocked via `testify/mock`. Handlers depend on small interfaces they define themselves, not concrete service types, specifically so this works without a database or Redis connection (92% coverage).
- **Integration** — tagged `//go:build integration`, excluded from the default `go test ./...` run so CI's fast path and local dev never need Docker just to run `go test`. These spin up a real `mysql:8.0` container via testcontainers-go, run the actual migrations, and exercise real queries (uniqueness constraints, transactions, joins) — the things mocks can't catch.

CI (`.github/workflows/ci.yml`) runs `go vet` + `golangci-lint`, the fast suite, and the integration suite (gated behind the first two passing) on every push and PR.

## Known limitations & tradeoffs

These are informed choices for a $0/month deployment, not oversights:

- **Render free-tier cold starts.** The service spins down after ~15 minutes idle; the first request after that takes several seconds while it wakes back up. Acceptable for a portfolio/demo project — a real production workload would justify a paid always-on tier, and nothing in the architecture would need to change to move to one.
- **TiDB / Upstash free-tier ceilings.** Both have request-volume and storage limits well above demo-scale traffic, but well below sustained production load. Chosen because they're the best available $0 option for a MySQL-compatible distributed DB and a serverless Redis, respectively — not because the limits weren't considered.
- **Single instance, but not single-instance-shaped code.** The free tier doesn't horizontally scale, but nothing in the app holds node-local state — the cache and rate limiter are already externalized to Redis — so scaling out later is a Render dashboard setting, not a rewrite.
- **No refresh tokens.** Access tokens are short-lived (15 min) with no refresh flow yet; a deliberate scope cut, not an oversight — re-authentication is the only path back in for now.
- **First-pass matching algorithm.** Scoring is a simple weighted sum (shared city/language/interests); it does an O(n) scan of candidate locals rather than a pre-indexed search, which is fine at demo scale and the first thing to revisit under real load.
