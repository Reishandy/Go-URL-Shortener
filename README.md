# Go URL Shortener

A simple URL shortener written in Go.

## Endpoints

### Web & Redirect

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| `GET` | `/` | Public | Renders the login screen or, when authenticated via session cookie, the link management UI. |
| `GET` | `/static/*` | Public | Serves embedded CSS and JS assets. |
| `GET` | `/{slug}` | Public | Redirects (`302 Found`) to the link's target URL and increments its click count, or renders the HTML 404 page if not found. |

### API

Protected endpoints accept either `Authorization: Bearer <token>` or the `HttpOnly` `session_token` cookie.

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| `GET` | `/api/v1/healthz` | Public | Returns service status, environment, and version. |
| `POST` | `/api/v1/auth/login` | Public | Exchanges `API_ADMIN_PASSWORD` for a token (returned as JSON and set as an `HttpOnly` cookie). |
| `POST` | `/api/v1/auth/logout` | Token / Cookie | Revokes the current token and clears the session cookie. |
| `GET` | `/api/v1/links` | Bearer | Lists all shortened links. |
| `GET` | `/api/v1/links/{id}` | Bearer | Retrieves a single link by ID. |
| `POST` | `/api/v1/links` | Bearer | Creates a new shortened link. |
| `PATCH` | `/api/v1/links/{id}` | Bearer | Updates an existing link (supports optional `version` conflict check). |
| `DELETE` | `/api/v1/links/{id}` | Bearer | Deletes a link by ID. |

> **Error responses:** Matched API endpoints return structured JSON errors (including `404` when a resource ID is not found). Unmatched routes and unknown short-link slugs render the HTML `404` page.

## Deployment

### Docker

Pull the image from GHCR (or build it yourself below) and run it with a directory mounted at `/app/data`:

```bash
docker run -d \
  --name url-shortener \
  --restart unless-stopped \
  -p 4000:4000 \
  -e API_ENV=production \
  -e API_ADMIN_PASSWORD=change-me \
  -v url-shortener-data:/app/data \
  ghcr.io/reishandy/go-url-shortener:<tag>
```

Mount a directory, not a single file, because SQLite runs in WAL mode and creates `-wal` and `-shm` files next to `links.db`. The container runs as UID/GID `1000`, so make sure a bind-mounted host directory is writable by `1000:1000`.

To build the image locally:

```bash
docker build \
  --build-arg VERSION="$(git describe --tags --always --dirty)" \
  -t url-shortener .
```

### Binary

```bash
CGO_ENABLED=0 go build \
  -ldflags="-s -w -X main.version=$(git describe --tags --always --dirty)" \
  -o url-shortener ./cmd/api

API_ENV=production \
API_ADMIN_PASSWORD=change-me \
API_DB_PATH=./data/links.db \
./url-shortener
```

### Environment variables

| Variable | Default | Description |
| --- | --- | --- |
| `API_ADMIN_PASSWORD` | required | Password used to log in at `POST /api/v1/auth/login`. |
| `API_ADDR` | `127.0.0.1:4000` (`:4000` in Docker) | Address to listen on. |
| `API_ENV` | `development` | `development` (text logs) or `production` (JSON logs). |
| `API_DB_PATH` | `./links.db` (`/app/data/links.db` in Docker) | Path to the SQLite database file. |
| `API_TRUST_PROXY` | `false` | Read client IP from the rightmost entry in `X-Forwarded-For` when running behind a reverse proxy. |
| `API_TRUSTED_ORIGINS` | empty | Comma-separated list of allowed origins for CORS and cross-origin checks. |
| `API_RATE_LIMIT_ENABLED` | `true` | Enable per-IP rate limiting. |
| `API_RATE_LIMIT_RPS` | `10` | Requests per second allowed per IP. |
| `API_RATE_LIMIT_BURST` | `20` | Burst size allowed per IP. |
| `API_TOKEN_EXPIRY_HOURS` | `24` | Lifetime of auth tokens in hours. |
