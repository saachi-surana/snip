# snip — URL Shortener with Analytics

A production-grade URL shortener with click analytics, built with **Go** (Chi router) + **React** (Vite + Tailwind).

```
snip/
├── backend/          Go API (Chi, PostgreSQL, Redis)
├── frontend/         React SPA (Vite, Tailwind, Recharts)
├── docker-compose.yml
├── Makefile
└── .env.example
```

## Quick Start

```bash
cp .env.example .env
docker compose up --build
```

- Frontend: http://localhost:5173
- Backend API: http://localhost:8080

That's it. Migrations run automatically on backend startup.

---

## Architecture

### Caching Strategy

```
Client → /{code}
         ↓
     Redis cache  ─── HIT ──→ 301 redirect + async click log
         ↓ MISS
     PostgreSQL   ─────────→ populate Redis (TTL 1h) → 301 redirect
```

Short-code → URL lookups are cached in Redis with a **1-hour TTL**. On every redirect:

1. Check Redis for `snip:{code}`
2. On miss, query PostgreSQL and populate the cache
3. Log the click event (IP, country, referrer, user agent) **asynchronously** in a goroutine — the redirect is never blocked by analytics

Country lookup uses the free [ip-api.com](http://ip-api.com) service (fire-and-forget, 2-second timeout).

### Auth

JWTs are signed with HS256 and expire after 24 hours. The frontend stores the token **in module memory only** — never in `localStorage` or cookies — so it is cleared on page refresh, forcing re-login.

Every user also gets a static `api_key` (hex-encoded 24 random bytes) for programmatic access via the `X-API-Key` header.

### Rate Limiting

In-memory token-bucket limiter (no Redis dependency for rate limiting):

| Endpoint | Limit | Key |
|---|---|---|
| `POST /api/links` | 10 req/min | user ID |
| `GET /{code}` | 100 req/min | IP address |

Returns `429 Too Many Requests` with a `Retry-After` header.

---

## API Reference

All `/api/*` routes require `Authorization: Bearer <jwt>` or `X-API-Key: <key>`.

### Auth

#### Register
```bash
curl -X POST http://localhost:8080/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"you@example.com","password":"hunter2hunter2"}'
# {"token":"eyJ..."}
```

#### Login
```bash
curl -X POST http://localhost:8080/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"you@example.com","password":"hunter2hunter2"}'
# {"token":"eyJ..."}
```

### Links

#### Create a short link
```bash
curl -X POST http://localhost:8080/api/links \
  -H 'Authorization: Bearer <token>' \
  -H 'Content-Type: application/json' \
  -d '{"original_url":"https://example.com/very/long/path"}'
# {"id":1,"short_code":"aB3xYz","original_url":"https://...","created_at":"..."}
```

After creation, a background goroutine fetches the destination URL and scrapes `og:title`, `og:description`, and `og:image`. These are stored in `preview_title`, `preview_description`, and `preview_image_url` on the link and returned by `GET /api/links`. Scraping uses a 5-second timeout; failures are silently ignored.

```bash
```

#### Create with custom alias and expiry
```bash
curl -X POST http://localhost:8080/api/links \
  -H 'Authorization: Bearer <token>' \
  -H 'Content-Type: application/json' \
  -d '{
    "original_url": "https://example.com",
    "custom_alias": "my-link",
    "expires_at": "2026-12-31T23:59:59Z"
  }'
```

#### List all links
```bash
curl http://localhost:8080/api/links \
  -H 'Authorization: Bearer <token>'
```

#### Delete a link
```bash
curl -X DELETE http://localhost:8080/api/links/aB3xYz \
  -H 'Authorization: Bearer <token>'
```

#### Get QR code (PNG image)
```bash
curl http://localhost:8080/api/links/aB3xYz/qr \
  -H 'Authorization: Bearer <token>' \
  --output qr.png
```

Returns a 256×256 PNG of the QR code encoding the short URL. The image is cached in Redis for 24 hours (`qr:{code}`).

#### Get analytics
```bash
curl http://localhost:8080/api/links/aB3xYz/analytics \
  -H 'Authorization: Bearer <token>'
# {
#   "total_clicks": 42,
#   "clicks_today": 5,
#   "created_at": "...",
#   "expires_at": null,
#   "time_series": [{"date":"2026-03-01","count":3}, ...],
#   "top_referrers": [{"value":"https://twitter.com","count":18}, ...],
#   "top_countries": [{"value":"United States","count":30}, ...]
# }
```

### Redirect

```bash
curl -L http://localhost:8080/aB3xYz
# → 301 to original URL
```

---

## Development

```bash
# Run all tests
make test

# Build Docker images
make build

# Start everything (auto-copies .env.example if .env missing)
make dev
```

### Running backend locally (outside Docker)

```bash
cd backend
export DATABASE_URL="postgres://snip:snipsecret@localhost:5432/snip?sslmode=disable"
export REDIS_URL="redis://localhost:6379"
export JWT_SECRET="dev-secret"
go run .
```

### Running frontend locally (outside Docker)

```bash
cd frontend
npm install
npm run dev
```

---

## Environment Variables

| Variable | Description | Default in .env.example |
|---|---|---|
| `POSTGRES_USER` | PostgreSQL username | `snip` |
| `POSTGRES_PASSWORD` | PostgreSQL password | `snipsecret` |
| `POSTGRES_DB` | PostgreSQL database name | `snip` |
| `JWT_SECRET` | HS256 signing secret (keep long & random) | `change-me-...` |

The `DATABASE_URL` and `REDIS_URL` are constructed automatically in `docker-compose.yml`.
