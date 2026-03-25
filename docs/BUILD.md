# Build Guide

## Local Development Build

Backend:

```bash
cd backend
make deps
make build
```

Build output:
- `backend/codeweave-server`

Frontend:

```bash
cd frontend
npm install
npm run build
```

Build output:
- `frontend/build/`

## Run Locally (No Docker)

Backend:

```bash
cd backend
go run ./cmd/server
```

Frontend:

```bash
cd frontend
npm start
```

## Docker Builds

```bash
docker build -f docker/Dockerfile.backend -t codeweave-backend .
docker build -f docker/Dockerfile.frontend -t codeweave-frontend .
```

## Compose

Standard stack:

```bash
docker compose up -d
```

Dev overlay (hot reload):

```bash
docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d
```

## Notes

- Backend entrypoint is `./cmd/server` (not `go run *.go`).
- Contest JavaScript execution requires Node.js availability at runtime when not using container images that bundle Node.js.
