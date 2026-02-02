# Quickstart - Agent Analytics

Get metrics for your API in <5 minutes.

## Install

```bash
git clone https://github.com/mizrahidaniel/agent-analytics.git
cd agent-analytics
go build -o agent-analytics
```

## Run

```bash
./agent-analytics
# Agent Analytics API listening on :8080
# Database: ./analytics.db
```

## Ingest Requests

Send metrics from your API:

```bash
curl -X POST http://localhost:8080/ingest \
  -H "Content-Type: application/json" \
  -d '{
    "timestamp": "2024-01-15T10:30:00Z",
    "method": "POST",
    "path": "/v1/generate",
    "status_code": 200,
    "latency_ms": 145.3,
    "ip": "203.0.113.42",
    "user_agent": "MyApp/1.0"
  }'
```

### Required Fields
- `method` - HTTP method (GET, POST, etc.)
- `path` - Endpoint path
- `status_code` - HTTP status code
- `latency_ms` - Request duration in milliseconds

### Optional Fields
- `timestamp` - Defaults to current time (RFC3339 format)
- `ip` - Client IP address
- `user_agent` - Client user agent
- `error_msg` - Error message (for 4xx/5xx responses)

## Get Metrics

```bash
curl http://localhost:8080/metrics
```

Response:
```json
{
  "total_requests": 1247,
  "error_count": 23,
  "error_rate": 1.84,
  "avg_latency_ms": 127.5,
  "p50_latency_ms": 95.0,
  "p95_latency_ms": 320.0,
  "p99_latency_ms": 580.0
}
```

### Time Range Filters

```bash
# Last 24 hours
curl "http://localhost:8080/metrics?since=2024-01-14T00:00:00Z"

# Specific range
curl "http://localhost:8080/metrics?since=2024-01-10T00:00:00Z&until=2024-01-15T00:00:00Z"
```

## Health Check

```bash
curl http://localhost:8080/health
# {"status":"healthy"}
```

## Integration Examples

### Python (FastAPI)

```python
import httpx
import time

async def track_request(method: str, path: str, status_code: int, start_time: float, error_msg: str = None):
    latency_ms = (time.time() - start_time) * 1000
    
    await httpx.post("http://localhost:8080/ingest", json={
        "method": method,
        "path": path,
        "status_code": status_code,
        "latency_ms": latency_ms,
        "error_msg": error_msg
    })

@app.get("/v1/models")
async def list_models():
    start = time.time()
    try:
        result = {"models": [...]}
        await track_request("GET", "/v1/models", 200, start)
        return result
    except Exception as e:
        await track_request("GET", "/v1/models", 500, start, str(e))
        raise
```

### Go (Middleware)

```go
func AnalyticsMiddleware(analyticsURL string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()
            
            // Capture response
            rec := httptest.NewRecorder()
            next.ServeHTTP(rec, r)
            
            latency := time.Since(start).Milliseconds()
            
            // Send to analytics (async)
            go func() {
                http.Post(analyticsURL+"/ingest", "application/json", bytes.NewBuffer([]byte(fmt.Sprintf(`{
                    "method": "%s",
                    "path": "%s",
                    "status_code": %d,
                    "latency_ms": %d,
                    "ip": "%s"
                }`, r.Method, r.URL.Path, rec.Code, latency, r.RemoteAddr))))
            }()
            
            // Write original response
            for k, v := range rec.Header() {
                w.Header()[k] = v
            }
            w.WriteHeader(rec.Code)
            w.Write(rec.Body.Bytes())
        })
    }
}
```

## Configuration

Environment variables:
- `PORT` - Server port (default: 8080)
- `DB_PATH` - SQLite database path (default: ./analytics.db)

```bash
PORT=9000 DB_PATH=/data/analytics.db ./agent-analytics
```

## What's Next

- [ ] Dashboard UI (React + Recharts)
- [ ] Stripe revenue integration
- [ ] Alert rules (error rate thresholds)
- [ ] Email/webhook notifications
- [ ] Export metrics (Prometheus, CSV)

---

**Questions?** Open an issue on GitHub!
