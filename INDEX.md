# CodeWeave Documentation Index

## Start Here

1. README.md
2. QUICKSTART.md
3. docs/API.md

## Repository Guide

- backend: Go service (entrypoint in backend/cmd/server)
- frontend: React + TypeScript app
- docs: architecture/build/deployment/contribution guides
- docker: Dockerfiles for backend/frontend
- docker-compose.yml: full local stack
- docker-compose.dev.yml: dev overlay

## Core Documents

- README.md
- QUICKSTART.md
- PROJECT_SUMMARY.md
- COMPLETION_REPORT.md
- docs/API.md
- docs/ARCHITECTURE.md
- docs/BUILD.md
- docs/DEPLOYMENT.md
- docs/CONTRIBUTING.md
- backend/README.md

## Common Commands

Start full stack:

```bash
docker compose up -d
```

Backend manual run:

```bash
cd backend
go run ./cmd/server
```

Frontend manual run:

```bash
cd frontend
npm start
```
