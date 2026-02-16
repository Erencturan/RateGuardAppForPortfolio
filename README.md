# RateGuard

Standalone API rate limiter and throttling service in Go. In-memory token bucket or sliding window, per-IP and per-API-key limits, global cap, Prometheus metrics, and hot config reload.

*Portfolio project: demonstrates concurrency control (mutex, atomics), Go performance, and a real infra-style problem.*

## Features

- **Token bucket** or **sliding window** limiter (configurable)
- **Per-IP** and **per-API-key** limits (API key via `X-API-Key` header)
- **Global** rate cap
- **Burst** handling via configurable burst size
- **Metrics** at `/metrics` (Prometheus)
- **Hot reload**: change `config.yaml` and POST `/reload` or wait for 30s poll

## Run

```bash
# From project root (default port 8081)
go run ./cmd/rateguard

# Different port
PORT=9090 go run ./cmd/rateguard

# Custom config path
CONFIG_PATH=./config.yaml go run ./cmd/rateguard
```

**Docker:**
```bash
docker build -t rateguard .
docker run -p 8081:8081 -v $(pwd)/config.yaml:/app/config.yaml rateguard
```

## Endpoints

| Path       | Method | Rate limited | Description        |
|-----------|--------|--------------|--------------------|
| `/`       | GET    | Yes          | Service info       |
| `/health` | GET    | Yes          | Health check       |
| `/metrics`| GET    | No           | Prometheus metrics |
| `/reload` | POST   | No           | Reload config      |

## Config

See `config.yaml`. Key fields:

- `limiter`: `token_bucket` or `sliding_window`
- `limits.defaults`: default RPS and burst
- `limits.global`: optional global cap
- `limits.per_ip`: per client IP
- `limits.per_key`: per `X-API-Key` (optional)

## Test

With the server running (`go run ./cmd/rateguard`), use `http://localhost:8081` (or your `PORT`).

```bash
# Health
curl http://localhost:8081/health
# → {"status":"ok"}

# Service info
curl http://localhost:8081/

# Prometheus metrics (allowed/rejected counts)
curl http://localhost:8081/metrics

# Reload config without restart
curl -X POST http://localhost:8081/reload
```

### How to see rate limiting (429)

To trigger **429 Too Many Requests** so you can see the limiter in action:

1. **Tighten limits** in `config.yaml` — under `limits.per_ip` set:
   ```yaml
   per_ip:
     rps: 2
     burst: 3
   ```
2. **Reload** without restarting the server:
   ```bash
   curl -X POST http://localhost:8081/reload
   ```
3. **Send a burst** of requests (more than the burst size):
   ```bash
   seq 1 8 | xargs -P8 -I{} curl -s -w "%{http_code}\n" -o /dev/null http://localhost:8081/
   ```
   You should see **three 200** and **five 429** (only 3 allowed per burst, rest rejected).

4. **Optional:** Restore defaults in `config.yaml` (`rps: 20`, `burst: 40`) and run `curl -X POST http://localhost:8081/reload` again.

## Tech

- Go 1.21+, Gin, in-memory store (`map` + `sync.RWMutex`)
- YAML config, Prometheus metrics, Docker
# RateGuardAppForPortfolio
