# ============================================================================
# ChessAI — project Makefile
#
# Convenience targets for the Go backend (./server) and the React Native /
# Expo mobile app (./mobile), plus Docker Compose orchestration.
#
# Usage: `make help`
# ============================================================================

# --- Configuration ----------------------------------------------------------
SERVER_DIR   := server
MOBILE_DIR   := mobile
BIN_DIR      := $(SERVER_DIR)/bin
BINARY       := $(BIN_DIR)/api
PKG          := ./...
COMPOSE      := docker compose

# Use bash for recipes where available (no-op on Windows/PowerShell make).
SHELL := /bin/sh

# Treat these as commands, not files.
.PHONY: help \
	setup tidy \
	run build test test-cover lint fmt vet check clean \
	mobile-install mobile-start mobile-android mobile-ios \
	mobile-typecheck mobile-lint mobile-format mobile-check \
	up down logs ps rebuild db-shell \
	verify

# Default target.
.DEFAULT_GOAL := help

# ----------------------------------------------------------------------------
# Help
# ----------------------------------------------------------------------------
help: ## Show this help
	@echo "ChessAI — available targets:"
	@echo ""
	@echo "  Backend (Go):"
	@echo "    setup           Install backend deps + copy .env"
	@echo "    run             Run the API server locally (go run)"
	@echo "    build           Build the API binary into $(BINARY)"
	@echo "    test            Run all Go tests"
	@echo "    test-cover      Run tests with a coverage report"
	@echo "    lint / vet      Static analysis (go vet)"
	@echo "    fmt             Format Go code (gofmt -w)"
	@echo "    check           fmt + vet + test"
	@echo "    tidy            go mod tidy"
	@echo "    clean           Remove build artifacts"
	@echo ""
	@echo "  Mobile (Expo / React Native):"
	@echo "    mobile-install  Install npm dependencies"
	@echo "    mobile-start    Start the Expo dev server"
	@echo "    mobile-android  Start on Android"
	@echo "    mobile-ios      Start on iOS"
	@echo "    mobile-typecheck  Run tsc --noEmit"
	@echo "    mobile-lint     Run ESLint"
	@echo "    mobile-format   Run Prettier --write"
	@echo "    mobile-check    typecheck + lint"
	@echo ""
	@echo "  Docker:"
	@echo "    up              Start Postgres + API (build if needed)"
	@echo "    down            Stop and remove containers"
	@echo "    rebuild         Rebuild images and restart"
	@echo "    logs            Tail API + DB logs"
	@echo "    ps              Show container status"
	@echo "    db-shell        Open a psql shell in the DB container"
	@echo ""
	@echo "    verify          Full local verification (backend + mobile)"

# ----------------------------------------------------------------------------
# Backend (Go)
# ----------------------------------------------------------------------------
setup: tidy ## Install backend deps and seed .env from the example
	@if [ ! -f $(SERVER_DIR)/.env ]; then \
		cp $(SERVER_DIR)/.env.example $(SERVER_DIR)/.env && \
		echo "Created $(SERVER_DIR)/.env from .env.example"; \
	else \
		echo "$(SERVER_DIR)/.env already exists — skipping"; \
	fi

tidy: ## Resolve and prune Go module dependencies
	cd $(SERVER_DIR) && go mod tidy

run: ## Run the API server locally
	cd $(SERVER_DIR) && go run ./cmd/api

build: ## Build the API binary
	cd $(SERVER_DIR) && go build -trimpath -ldflags="-s -w" -o bin/api ./cmd/api
	@echo "Built $(BINARY)"

test: ## Run all backend tests
	cd $(SERVER_DIR) && go test $(PKG)

test-cover: ## Run tests with coverage and print a summary
	cd $(SERVER_DIR) && go test -coverprofile=coverage.out $(PKG) && \
		go tool cover -func=coverage.out | tail -n 1

vet: ## Run go vet
	cd $(SERVER_DIR) && go vet $(PKG)

lint: vet ## Alias for vet (static analysis)

fmt: ## Format Go source
	cd $(SERVER_DIR) && gofmt -w .

check: fmt vet test ## Format, vet and test the backend

clean: ## Remove backend build artifacts
	rm -rf $(BIN_DIR) $(SERVER_DIR)/coverage.out

# ----------------------------------------------------------------------------
# Mobile (Expo / React Native)
# ----------------------------------------------------------------------------
mobile-install: ## Install mobile dependencies
	cd $(MOBILE_DIR) && npm install

mobile-start: ## Start the Expo dev server
	cd $(MOBILE_DIR) && npm start

mobile-android: ## Run the app on an Android device/emulator
	cd $(MOBILE_DIR) && npm run android

mobile-ios: ## Run the app on an iOS simulator
	cd $(MOBILE_DIR) && npm run ios

mobile-typecheck: ## Type-check the mobile app
	cd $(MOBILE_DIR) && npm run typecheck

mobile-lint: ## Lint the mobile app
	cd $(MOBILE_DIR) && npm run lint

mobile-format: ## Format the mobile app with Prettier
	cd $(MOBILE_DIR) && npm run format

mobile-check: mobile-typecheck mobile-lint ## Type-check + lint the mobile app

# ----------------------------------------------------------------------------
# Docker
# ----------------------------------------------------------------------------
up: ## Start Postgres + API (builds images if needed)
	$(COMPOSE) up --build

down: ## Stop and remove containers
	$(COMPOSE) down

rebuild: ## Rebuild images from scratch and restart
	$(COMPOSE) build --no-cache && $(COMPOSE) up

logs: ## Tail logs from all services
	$(COMPOSE) logs -f

ps: ## Show running containers
	$(COMPOSE) ps

db-shell: ## Open a psql shell inside the database container
	$(COMPOSE) exec db psql -U chess -d chess

# ----------------------------------------------------------------------------
# Aggregate
# ----------------------------------------------------------------------------
verify: check mobile-check ## Run full local verification (backend + mobile)
	@echo "All checks passed."
