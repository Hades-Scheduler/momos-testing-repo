# ip-echo

A tiny example app that shows the IP address and request details the server sees
about your connection, similar to `test.schrimpe.de`.

- **server/** - Go HTTP server exposing `/api/request-info`
- **web/** - TypeScript + React frontend (Vite) that renders the details
- **docker-compose.yml** - runs both behind nginx with one command

## Run with Docker (recommended)

```bash
docker compose up --build
```

Then open <http://localhost:8080>.

nginx serves the built frontend and proxies `/api/*` to the Go server, forwarding
`X-Forwarded-For` / `X-Real-IP` so the server reports the original client IP.

## What it shows

- Client IP (honouring reverse-proxy headers)
- HTTP method, path, protocol, scheme, host, TLS status
- User agent, language, referer
- The full set of request headers

## Local development (without Docker)

Run the two pieces in separate terminals:

```bash
# Terminal 1 - Go server on :8080
cd server
go run .

# Terminal 2 - Vite dev server on :5173 (proxies /api to :8080)
cd web
npm install
npm run dev
```

Open <http://localhost:5173>.

## API

`GET /api/request-info` returns JSON describing the request:

```json
{
  "clientIP": "203.0.113.7",
  "method": "GET",
  "protocol": "HTTP/1.1",
  "scheme": "http",
  "host": "localhost:8080",
  "userAgent": "...",
  "headers": { "...": ["..."] },
  "timestamp": "2026-08-20T13:51:43Z"
}
```

`GET /api/health` returns `{"status":"ok"}`.

## Configuration

| Variable      | Default | Description                     |
| ------------- | ------- | ------------------------------- |
| `LISTEN_ADDR` | `:8080` | Address the Go server binds to. |
