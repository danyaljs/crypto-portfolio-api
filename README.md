# Crypto Portfolio API

> ⚠️ **Practice Project** — This is a portfolio project built for learning purposes and to demonstrate backend development skills in Go. It is not intended for production use with real assets.

A production-grade REST API for managing cryptocurrency portfolios and price alerts, showcasing modern Go backend development practices.

## About This Project

This project was built to practice and demonstrate:

- Clean architecture and project structure in Go
- RESTful API design with proper versioning
- Authentication & authorization (JWT with refresh tokens)
- Database design and migrations (PostgreSQL)
- Caching and rate limiting (Redis)
- Middleware patterns (logging, auth, rate limiting, CORS)
- Graceful shutdown and operational best practices
- Docker containerization
- Testing strategies (unit + integration)

## Features

- [x] Health check endpoints
- [x] Graceful shutdown
- [ ] User registration & login
- [ ] JWT authentication (access + refresh tokens)
- [ ] Portfolio management (CRUD)
- [ ] Holdings tracking
- [ ] Portfolio valuation
- [ ] Price alerts
- [ ] Admin endpoints
- [ ] Rate limiting (Redis-backed)

## Tech Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.24 |
| Framework | Gin |
| Database | PostgreSQL |
| Cache | Redis |
| Auth | JWT (access + refresh tokens) |
| Logging | Zap (structured logging) |
| Config | Environment variables |

## Project Structure

```
├── cmd/server/          # Application entrypoint
├── internal/
│   ├── config/          # Configuration loading
│   ├── handler/v1/      # HTTP handlers (delivery layer)
│   ├── middleware/      # HTTP middleware
│   ├── model/           # Domain models
│   ├── repository/      # Data access layer
│   ├── service/         # Business logic
│   └── pkg/             # Internal utilities
├── migrations/          # Database migrations
└── scripts/             # Helper scripts
```

## Getting Started

### Prerequisites

- Go 1.24+
- PostgreSQL (coming soon)
- Redis (coming soon)

### Run Locally

```bash
# Clone the repo
git clone https://github.com/danyaljs/crypto-portfolio-api.git
cd crypto-portfolio-api

# Copy environment template
cp .env.example .env

# Run the server
go run cmd/server/main.go
```

### Health Check

```bash
curl http://localhost:8080/health
# {"service":"crypto-portfolio-api","status":"healthy"}

curl http://localhost:8080/api/v1/ping
# {"message":"pong"}
```

## API Endpoints

### Health

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | General health status |
| GET | `/health/live` | Liveness probe (for K8s) |
| GET | `/health/ready` | Readiness probe (for K8s) |

### API v1

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/ping` | Ping/pong test |

*More endpoints coming soon...*

## Project Status

🚧 **Work in Progress**

This project is being built step-by-step as a learning exercise. Check back for updates!

## License

MIT
