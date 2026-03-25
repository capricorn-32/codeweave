# Architecture Overview

## System Components

CodeWeave is a monorepo with two primary runtime components:

- Frontend: React + TypeScript web client
- Backend: Go (Gin) API + WebSocket server

Supporting services in local/container environments:

- PostgreSQL (primary data store)
- Redis (available in compose stack)

## High-Level Flow

1. User authenticates via JWT endpoints.
2. Frontend calls REST APIs for sessions/files/contests.
3. Frontend opens WebSocket connection per session for live collaboration.
4. Backend persists entities and version history in PostgreSQL.

## Backend Module Layout

Backend entrypoint: `backend/cmd/server/main.go`

Router wiring: `backend/cmd/server/router.go`

Main modules under `backend/internal`:

- `auth`: token management and auth logic
- `user`: signup/signin/profile handlers and services
- `session`: session CRUD, collaborators, presence
- `file`: session-scoped file CRUD and version history
- `compiler`: C++/Python compile handlers and service
- `contest`: contests, problems, run-sample, submit, submissions
- `websocket`: real-time hub and socket client lifecycle
- `middleware`: auth/cors/logging/error/session-access guards
- `db`: connection bootstrap and schema initialization
- `config`: env/config loading

## Request Lifecycle

1. Request reaches Gin router.
2. Common middleware executes (CORS/logging/error handling).
3. Protected routes pass through JWT auth middleware.
4. Module handler validates payload/params.
5. Service layer executes business rules.
6. Repository layer performs DB access.
7. Structured JSON response returned.

## Session and File Model

- Sessions are owned by users.
- Collaborators can be attached with scoped roles.
- Files are scoped under a session route namespace:
  - `/api/v1/sessions/:id/files/*`
- Version history is file-level and session-scoped.

## Contest Model

Contest workflow is owner-driven for creation and participant-driven for solving:

- Owner creates contest and problems.
- Problem creation uploads hidden tests as zip and sample tests via JSON.
- Participants run sample tests and submit solutions.
- Submission results are persisted with verdict, passed counts, and case-level details.

Runtime note:

- JavaScript contest evaluation currently requires Node.js in backend runtime environments.

## Realtime Collaboration

WebSocket endpoint:

- `/ws/:session_id?token=<access-token>&username=<optional>`

Behavior:

- Token is validated at connection time.
- Hub tracks clients by session.
- Broadcast supports collaborative editor events and presence signals.

## Deployment Shapes

- Docker compose: full local stack
- Docker compose + dev overlay: hot reload workflows
- Manual local: run backend and frontend separately

## Reliability and Operations

- Graceful HTTP server shutdown on interrupt
- Schema initialization at backend startup
- Structured middleware-based error responses
- JWT-based access control for protected APIs
