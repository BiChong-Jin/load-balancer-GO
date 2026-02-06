# Load Balancer in Go

A lightweight HTTP load balancer built from scratch in Go.

## Features

- **Round-robin load balancing** - distributes requests evenly across backends
- **Health checking** - periodic TCP health checks on backend servers
- **Automatic failover** - routes around unhealthy backends
- **Reverse proxying** - transparent HTTP request forwarding

## Project Structure

```
load_balancer_golang/
├── cmd/
│   └── loadbalancer/
│       └── main.go              # Entry point
├── internal/
│   ├── balancer/
│   │   └── roundrobin.go        # Load balancer HTTP handler
│   ├── config/
│   │   └── config.go            # YAML configuration loader
│   ├── health/
│   │   └── checker.go           # Background health checker
│   ├── pool/
│   │   └── pool.go              # Server pool management
│   ├── proxy/
│   │   └── proxy.go             # Reverse proxy factory
│   └── server/
│       └── backend.go           # Backend server representation
├── config.yaml                  # Configuration file
├── go.mod
└── README.md
```

## Configuration

Edit `config.yaml`:

```yaml
port: 8080                          # Load balancer listening port
backends:                           # List of backend servers
  - "http://localhost:8081"
  - "http://localhost:8082"
  - "http://localhost:8083"
health_check_path: "/health"        # Health check endpoint (reserved)
health_check_interval_seconds: 10   # Health check frequency
```

## Usage

### 1. Install dependencies

```bash
go mod tidy
```

### 2. Start backend servers

Start your application servers on the ports specified in `config.yaml`.

For testing, you can use simple HTTP servers:

```bash
# Terminal 1
python3 -m http.server 8081

# Terminal 2
python3 -m http.server 8082

# Terminal 3
python3 -m http.server 8083
```

### 3. Run the load balancer

```bash
go run cmd/loadbalancer/main.go
```

### 4. Send requests

```bash
curl http://localhost:8080
```

Requests will be distributed across healthy backends in round-robin order.

## How It Works

```
                         ┌──► Backend 1 (8081)
                         │
Client ──► Load Balancer ├──► Backend 2 (8082)
           (8080)        │
                         └──► Backend 3 (8083)
```

1. Client sends request to load balancer
2. Load balancer selects next healthy backend (round-robin)
3. Request is forwarded via reverse proxy
4. Response is returned to client

### Health Checking

- Background goroutine checks all backends periodically
- Uses TCP connection to verify backend availability
- Unhealthy backends are automatically skipped
- Backends are marked healthy again once they recover

## Architecture

| Component | Responsibility |
|-----------|----------------|
| `ServerPool` | Manages backend list, round-robin selection |
| `Backend` | Represents a single backend with health status |
| `LoadBalancer` | HTTP handler that routes requests |
| `HealthChecker` | Background health monitoring |
| `ReverseProxy` | Forwards requests to backends |

## License

MIT
