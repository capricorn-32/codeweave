# CodeWeave

## Product Showcase

### Live Compile Demo

![CodeWeave Live Compile Demo](ss/editor-code-compilation-view.gif)

High-quality video: [editor-code-compilation-view.mov](ss/editor-code-compilation-view.mov)

### Landing Page

![CodeWeave Landing Page](ss/landing-page.png)

### Homepage

![CodeWeave Homepage View 1](ss/homepage-view-1.png)
![CodeWeave Homepage View 2](ss/homepage-view-2.png)

### Editor And Session Views

![CodeWeave Session Editor View](ss/session-editor-view.png)
![CodeWeave Contest Editor View](ss/contest-editor-view.png)

### Contest Creation

![CodeWeave Contest Create View](ss/contest-create-view.png)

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

## Compiler Flow (Request to Output)

The compiler pipeline is synchronous from API caller perspective: the request waits until execution finishes and then returns final output/verdict.

```mermaid
flowchart TD
	A[Frontend sends POST /api/v1/sessions/:id/compile/:language<br/>Body: language, code, input] --> B[Compile Handler<br/>Validate and bind JSON]
	B --> C[Compiler Service submitAndWait]
	C --> D[Create Submission ID and result channel]
	D --> E[Push submission to WorkerPool queue]
	E --> F[Worker picks submission]
	F --> G{Language}

	G -->|cpp| H[DockerExecutor ExecuteCpp]
	G -->|python| I[DockerExecutor ExecutePython]

	H --> J[Create temp workspace in /tmp]
	I --> J
	J --> K[Write source and optional input files]
	K --> L[Run sandbox container with limits<br/>CPU, memory, pids, file size, no network]
	L --> M{Result}

	M -->|compile/runtime error| N[Build error payload<br/>success=false, verdict=RE/TLE/MLE]
	M -->|success| O[Build success payload<br/>success=true, verdict=AC, stdout/stderr]

	N --> P[Worker sends ExecutionResult to channel]
	O --> P
	P --> Q[Service returns CompileResponse<br/>status=COMPLETED, output/error, execution_time_ms]
	Q --> R[Frontend output panel renders stdout/stderr and verdict]
```

Step summary:
- Request reaches compile route for C++ or Python.
- Service enqueues submission and waits for worker completion.
- Worker executes code through Docker sandbox with security/resource constraints.
- Executor returns success/error details with verdict.
- Service responds with final CompileResponse consumed by frontend output panel.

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
