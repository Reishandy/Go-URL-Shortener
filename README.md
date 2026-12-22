# Go URL Shortener

A simple URL shortener written in Go.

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

### Health check

`GET /api/v1/healthz` returns service status, environment, and version.
