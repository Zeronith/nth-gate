# NthGate

A lightweight, general-purpose API gateway written in Go.

## What it does

nthgate sits in front of your backend services and routes incoming requests based on a simple config file. No bloat, no complex setup.

```
Client → nthgate → Backend Service
```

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
  - path: /orders
    target: http://localhost:4000
```

## Run

```bash
go run main.go
```

Your gateway is now running on `http://localhost:8080`.

Requests to `/users/*` will be forwarded to `http://localhost:3000` and requests to `/orders/*` will be forwarded to `http://localhost:4000`.

## Requirements

- Go 1.21+

## License

MIT