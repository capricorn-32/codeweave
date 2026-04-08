SHELL := /bin/bash

COMPOSE_DEV := docker compose -f docker-compose.dev.yml
COMPOSE_PROD := docker compose -f docker-compose.yml

POSTGRES_IMAGE ?= postgres:16-alpine
DEV_DB_CONTAINER ?= codeweave-db-dev
PROD_DB_CONTAINER ?= codeweave-db-prod

DEV_DB_PORT ?= 5432
PROD_DB_PORT ?= 5433

DEV_DB_USER ?= postgres
DEV_DB_PASSWORD ?= postgres
DEV_DB_NAME ?= codeweave

PROD_DB_USER ?= postgres
PROD_DB_PASSWORD ?= postgres
PROD_DB_NAME ?= codeweave

FRONTEND_PORT ?= 3000

.PHONY: help \
	dev-db-up dev-db-down dev-db-logs \
	dev-backend dev-frontend dev-start \
	dev-up dev-down dev-logs \
	prod-db-up prod-db-down prod-db-logs \
	prod-backend-build prod-backend-run prod-frontend-build prod-frontend-run prod-start \
	prod-up prod-down prod-logs

help:
	@echo "Available targets:"
	@echo "  dev-db-up           Start PostgreSQL for development"
	@echo "  dev-db-down         Stop and remove development PostgreSQL"
	@echo "  dev-db-logs         Tail development PostgreSQL logs"
	@echo "  dev-backend         Start backend container in development mode"
	@echo "  dev-frontend        Start frontend container in development mode"
	@echo "  dev-start           Start development DB, backend and frontend (foreground)"
	@echo "  dev-up              Start full development stack in detached mode"
	@echo "  dev-down            Stop full development stack"
	@echo "  dev-logs            Tail logs for development stack"
	@echo "  prod-db-up          Start PostgreSQL for production"
	@echo "  prod-db-down        Stop and remove production PostgreSQL"
	@echo "  prod-db-logs        Tail production PostgreSQL logs"
	@echo "  prod-backend-build  Build backend production image"
	@echo "  prod-backend-run    Start backend container in production mode"
	@echo "  prod-frontend-build Build frontend production image"
	@echo "  prod-frontend-run   Start frontend container in production mode"
	@echo "  prod-start          Start production DB, backend and frontend (foreground)"
	@echo "  prod-up             Start full production stack in detached mode"
	@echo "  prod-down           Stop full production stack"
	@echo "  prod-logs           Tail logs for production stack"

# Development targets

dev-db-up:
	@$(COMPOSE_DEV) up -d db
	@echo "Development database started on localhost:$(DEV_DB_PORT)"

dev-db-down:
	@$(COMPOSE_DEV) stop db
	@$(COMPOSE_DEV) rm -f db
	@echo "Development database stopped"

dev-db-logs:
	$(COMPOSE_DEV) logs -f db

dev-backend:
	$(COMPOSE_DEV) up --build backend

dev-frontend:
	$(COMPOSE_DEV) up --build frontend

dev-start:
	$(COMPOSE_DEV) up --build

dev-up:
	$(COMPOSE_DEV) up --build -d

dev-down:
	$(COMPOSE_DEV) down

dev-logs:
	$(COMPOSE_DEV) logs -f

# Production targets

prod-db-up:
	@$(COMPOSE_PROD) up -d db
	@echo "Production database started on localhost:$(PROD_DB_PORT)"

prod-db-down:
	@$(COMPOSE_PROD) stop db
	@$(COMPOSE_PROD) rm -f db
	@echo "Production database stopped"

prod-db-logs:
	$(COMPOSE_PROD) logs -f db

prod-backend-build:
	$(COMPOSE_PROD) build backend

prod-backend-run:
	$(COMPOSE_PROD) up --build backend

prod-frontend-build:
	$(COMPOSE_PROD) build frontend

prod-frontend-run:
	$(COMPOSE_PROD) up --build frontend

prod-start:
	$(COMPOSE_PROD) up --build

prod-up:
	$(COMPOSE_PROD) up --build -d

prod-down:
	$(COMPOSE_PROD) down

prod-logs:
	$(COMPOSE_PROD) logs -f
