# Quick Start

## Prerequisites

- Docker Desktop, or
- Go 1.21+, Node.js 18+, PostgreSQL 15+

## Fast Path (Docker)

```bash
cd /path/to/codeweave1
docker compose up -d
```

Open:
- Frontend: http://localhost:3000
- Backend: http://localhost:8080

Logs:

```bash
docker compose logs -f backend frontend
```

## Dev Overlay (Hot Reload)

```bash
docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d
docker compose -f docker-compose.yml -f docker-compose.dev.yml logs -f backend frontend
```

Stop overlay:

```bash
docker compose -f docker-compose.yml -f docker-compose.dev.yml down
```

## Manual Run

Backend:

```bash
cd backend
go mod download
go run ./cmd/server
```

Frontend:

```bash
cd frontend
npm install
npm start
```

## Contest Runtime Note

Contest run-sample and submit currently execute JavaScript code through Node.js. Ensure Node.js is installed when backend runs directly on host.

## Useful Commands

Backend:

```bash
cd backend
make run
make test
make fmt
```

Frontend:

```bash
cd frontend
npm start
npm run build
```

## Basic API Smoke Test

Create account:

```bash
curl -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","username":"testuser","password":"password123"}'
```

Login:

```bash
curl -X POST http://localhost:8080/api/v1/auth/signin \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'
```
