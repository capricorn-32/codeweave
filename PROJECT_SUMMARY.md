# CodeWeave Project Summary

## Overview

CodeWeave is a collaborative coding platform with:

- JWT-authenticated REST APIs
- Session-based multi-user collaboration
- WebSocket-powered realtime updates
- Session-scoped file CRUD and version history
- Session-scoped C++/Python compile endpoints
- Contest lifecycle APIs (create contest, create problems, run sample, submit, submissions)

## Current Repository Shape

- `backend/`: Go service (`cmd/server` entrypoint, domain modules under `internal/*`)
- `frontend/`: React + TypeScript app
- `docs/`: API, architecture, build, deployment, contribution guides
- `docker/`: Backend/frontend Dockerfiles
- `docker-compose.yml`: full local stack
- `docker-compose.dev.yml`: development overlay

## Backend Modules

- `auth`, `user`: authentication and profile
- `session`: sessions, collaborators, presence
- `file`: session files and versions
- `compiler`: compile handlers/services
- `contest`: contests, problems, submissions
- `websocket`: socket hub + clients
- `middleware`: cross-cutting request guards
- `db`: connection and schema initialization

## Frontend Highlights

- Auth flow and protected routes
- Dashboard/session views
- Collaborative editor page
- Contest pages for create and participation flows
- Centralized API service modules

## Runtime Notes

- Backend starts schema initialization at boot.
- Contest JavaScript evaluation currently expects Node.js available in backend runtime.

## Primary References

- `README.md`
- `QUICKSTART.md`
- `docs/API.md`
- `docs/ARCHITECTURE.md`
- `docs/BUILD.md`
