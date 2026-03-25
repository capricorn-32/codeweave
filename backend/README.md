# CodeWeave Backend

Go API backend for collaborative editing, compilation workflows, and contest execution.

## Structure

```
backend/
├── cmd/server/          # Entrypoint and router wiring
├── internal/
│   ├── auth/
│   ├── compiler/
│   ├── config/
│   ├── contest/
│   ├── db/
│   ├── file/
│   ├── middleware/
│   ├── session/
│   ├── user/
│   └── websocket/
├── pkg/errors/
├── Makefile
└── README.md
```

## Local Run

```bash
cd backend
go mod download
go run ./cmd/server
```

Or with Makefile:

```bash
cd backend
make run
```

## Build and Test

```bash
cd backend
make build
make test
make fmt
```

## Environment Variables

Typical local configuration:

```env
PORT=8080
APP_ENV=development

DB_HOST=localhost
DB_PORT=5432
DB_NAME=codeweave
DB_USER=postgres
DB_PASSWORD=postgres
DB_SSLMODE=disable

JWT_SECRET=your-super-secret-key
JWT_ACCESS_DURATION=60
JWT_REFRESH_DURATION=24

COMPILER_CPP_TIMEOUT=5
COMPILER_PYTHON_TIMEOUT=5
```

## Endpoint Groups

- Auth: POST /api/v1/auth/signup, POST /api/v1/auth/signin
- Profile: GET /api/v1/auth/me, PUT /api/v1/auth/me
- Sessions: CRUD, collaborators, presence under /api/v1/sessions/*
- Files (session-scoped): /api/v1/sessions/:id/files/*
- Compile (session-scoped): /api/v1/sessions/:id/compile/cpp|python
- Contests: /api/v1/contests/*
- Health: GET /health
- WebSocket: GET /ws/:session_id?token=<access-token>&username=<optional>

For detailed request/response examples, see ../docs/API.md.

## Contest Runtime Note

Contest run-sample and submit currently execute JavaScript user code through Node.js. Ensure Node.js is available in runtime environments where contest code execution is enabled.
