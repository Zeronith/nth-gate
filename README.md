# nthgate

A lightweight, general-purpose API gateway written in Go. Route requests, authenticate users, and protect your services with a simple config file.

```
Client → nthgate → Backend Services
```

## Features

- **Dynamic routing** — route requests to different backends based on path
- **Rate limiting** — sliding window rate limiting per IP address
- **JWT authentication** — validate JWT tokens per route
- **Request logging** — log incoming requests per route
- **Per-route middleware** — each route controls its own middleware

## Install

```bash
git clone https://github.com/Zeronith/nth-gate.git
cd nth-gate
go build -o nthgate .
```

## Configure

Create a `config.yml` in the project root:

```yaml
server:
  port: 8080

routes:
  - path: /users
    target: http://localhost:3000
    middleware:
      logging:
        enabled: true
      rate_limit:
        requests: 100
        duration_in_minute: 1

  - path: /payments
    target: http://localhost:4000
    middleware:
      logging:
        enabled: true
      rate_limit:
        requests: 50
        duration_in_minute: 1
      auth:
        secret_env: JWT_SECRET
        algorithm: HS256

  - path: /orders
    target: http://localhost:5000
```

## Middleware

### Rate Limiting
Limits requests per IP using a sliding window algorithm.

```yaml
rate_limit:
  requests: 100           # max requests allowed
  duration_in_minute: 1   # within this time window
```

### JWT Authentication
Validates JWT tokens from the `Authorization: Bearer <token>` header.

```yaml
auth:
  secret_env: JWT_SECRET  # name of the environment variable holding the secret
  algorithm: HS256         # signing algorithm (HS256, HS384, HS512)
```

Set your secret as an environment variable:
```bash
export JWT_SECRET=your-secret-key
```

### Logging
Logs incoming requests including IP address and HTTP method.

```yaml
logging:
  enabled: true
```

## Run

```bash
go run main.go
```

Your gateway is now running on `http://localhost:8080`.

## Requirements

- Go 1.21+

## License

MIT