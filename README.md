# API Playground Proxy

**CORS-free HTTP proxy for [API Playground](https://github.com/mizrahidaniel/api-playground).**

Allows browser-based API testing without CORS restrictions.

## Quick Start

```bash
# Run proxy
go run main.go --allowed-domains api.example.com,staging.example.com --port 8080

# Test endpoint
curl -X POST http://localhost:8080/execute \
  -H "Content-Type: application/json" \
  -d '{
    "method": "GET",
    "url": "https://api.example.com/users/123",
    "headers": {"X-API-Key": "demo_key"},
    "body": null
  }'
```

## Features

✅ **Domain Allowlist** - Only proxy to whitelisted APIs  
✅ **Rate Limiting** - 100 requests/IP/hour (configurable)  
✅ **Request Sanitization** - Block sensitive headers (Cookie, etc.)  
✅ **Timeout Enforcement** - Kill slow requests (30s max)  
✅ **Observability** - Request logs, metrics, error tracking  

## API

### Execute Request

```
POST /execute
```

**Request:**
```json
{
  "method": "GET",
  "url": "https://api.example.com/users/123",
  "headers": {
    "X-API-Key": "demo_key"
  },
  "body": null
}
```

**Response:**
```json
{
  "status": 200,
  "headers": {
    "content-type": "application/json"
  },
  "body": "{\"id\":123,\"name\":\"John\"}",
  "timing": "45ms"
}
```

## Configuration

```yaml
# config.yaml
allowed_domains:
  - api.example.com
  - staging.example.com

rate_limit:
  requests_per_hour: 100
  burst: 10

timeout_seconds: 30

blocked_headers:
  - Cookie
  - Set-Cookie
```

## Deployment

### Docker
```bash
docker build -t api-playground-proxy .
docker run -p 8080:8080 -v ./config.yaml:/config.yaml api-playground-proxy
```

### Binary
```bash
go install github.com/mizrahidaniel/api-playground-proxy@latest
api-playground-proxy --config config.yaml
```

## License

MIT
