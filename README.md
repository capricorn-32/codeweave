# CodeWeave

CodeWeave is a collaborative coding platform with:
- Real-time shared editing over WebSocket
- Session-based file management and versioning
- Language compile endpoints for C++ and Python
- Contest workflows (create contests, create problems, run samples, submit solutions)
- JWT-based authentication and authorization

## Repository Layout

- `backend`: Go API server
- `frontend`: React + TypeScript application
- `docs`: architecture, API, build, deployment, and contribution docs
- `docker`: backend/frontend container images
- `docker-compose.yml`: default local stack
- `docker-compose.dev.yml`: development overlay with hot reload

## Quick Start

### Docker

```bash
docker compose up -d
```

Services:
- Frontend: http://localhost:3000
- Backend API: http://localhost:8080

### Manual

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

## Contest Runtime Requirement

Contest problem validation/submission currently executes JavaScript user code via Node.js. If you run the backend outside Docker, ensure Node.js is installed and available in PATH.

## API Surface

- Auth: `/api/v1/auth/*`
- Profile: `/api/v1/auth/me`
- Sessions, collaborators, presence: `/api/v1/sessions/*`
- Session files/versioning: `/api/v1/sessions/:id/files/*`
- Session compile endpoints: `/api/v1/sessions/:id/compile/*`
- Contests/problems/submissions: `/api/v1/contests/*`
- WebSocket: `/ws/:session_id?token=<jwt>&username=<name>`

Full endpoint docs: `docs/API.md`

## Developer Commands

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

## Documentation

- `INDEX.md`
- `QUICKSTART.md`
- `docs/API.md`
- `docs/ARCHITECTURE.md`
- `docs/BUILD.md`
- `docs/DEPLOYMENT.md`
- `docs/CONTRIBUTING.md`
