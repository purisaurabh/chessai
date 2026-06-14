# ♞ ChessAI — Cross-Platform Chess AI App

Play chess against the open-source **Stockfish** engine. Cross-platform mobile
client built with **React Native (Expo) + TypeScript**, backed by a **Go**
(`gorilla/mux`) API using clean architecture, PostgreSQL, JWT auth and a pooled
Stockfish integration over the UCI protocol.

> 100% free to run locally — no paid APIs, subscriptions or external AI services.

---

## ✨ Features

- **Play vs Stockfish** with 4 difficulty levels (Beginner → Expert) that map to
  real engine search depth + skill-level settings. Difficulty is changeable
  before and during a game.
- **Authoritative chess rules** validated server-side: legal move generation,
  castling, en passant, promotion, check / checkmate / stalemate, threefold
  repetition, fifty-move rule and insufficient material.
- **Polished UI (2026-grade)**: light/dark theme, gradients, shadows, spring
  micro-interactions, animated splash, haptics, loading skeletons and empty
  states.
- **Interactive board**: tap-to-move with legal-move hints, last-move and check
  highlighting, captured-piece trays with material advantage, move history and a
  promotion picker.
- **Screens**: Splash, Home, New Game, Game, Match History, Statistics,
  Settings, About.
- **Backend**: REST + WebSocket, structured logging (`slog`), centralized typed
  errors, request validation, env-based config, graceful shutdown, embedded SQL
  migrations and an engine pool with automatic process recovery.

## 🏗️ Architecture

```
chess/
├── docker-compose.yml          # Postgres + API (Stockfish bundled in image)
├── server/                     # Go backend (clean architecture)
│   ├── cmd/api/                # entrypoint (wiring + graceful shutdown)
│   ├── internal/
│   │   ├── config/             # env-based typed configuration
│   │   ├── domain/             # entities + domain errors (pure)
│   │   ├── service/            # use-cases
│   │   │   ├── engine/         # Stockfish UCI engine + pool
│   │   │   └── chesslogic/     # rules engine (notnil/chess wrapper)
│   │   ├── repository/postgres # pgx repositories
│   │   ├── migrations/         # embedded SQL migrations
│   │   └── transport/http/     # router, handlers, middleware, websocket
│   └── pkg/                    # logger, apperror, response (reusable)
└── mobile/                     # React Native (Expo) + TypeScript
    └── src/
        ├── app/navigation/     # React Navigation stack
        ├── theme/              # light/dark theme system
        ├── store/              # Zustand stores (persisted settings + game)
        ├── services/api/       # centralized API service layer (axios)
        ├── components/         # shared UI (Button, Card, Screen)
        ├── features/           # feature-based screens
        │   ├── splash/ home/ game/ history/ statistics/ settings/ about/
        └── utils/              # haptics, sound
```

The layering enforces dependencies pointing inward: `transport → service →
domain`, with `repository` and `engine` as outward adapters behind interfaces
(`service/ports.go`). This keeps the core testable and ready to extend (e.g.
real-time multiplayer via the existing WebSocket hub).

---

## 🚀 Quick Start

### 1. Backend (Docker — recommended)

Requires Docker. Stockfish is installed inside the API image automatically.

```bash
docker compose up --build      # or: make up
```

The API is now live at `http://localhost:8080` (health: `GET /health`).
PostgreSQL migrations run automatically on startup.

#### Backend without Docker

```bash
# Install Stockfish and ensure it's on PATH (or set STOCKFISH_PATH).
#   macOS:   brew install stockfish
#   Ubuntu:  sudo apt-get install stockfish
#   Windows: download from https://stockfishchess.org/download/ and set STOCKFISH_PATH
cd server
cp .env.example .env          # adjust DB creds / STOCKFISH_PATH as needed
go run ./cmd/api
```

### 2. Mobile (Expo)

```bash
cd mobile
npm install
npm start            # then press "a" (Android), "i" (iOS) or scan the QR in Expo Go
```

**Pointing the app at your backend** — edit `mobile/app.json` →
`expo.extra.apiBaseUrl`:

- Android emulator: `http://10.0.2.2:8080`
- iOS simulator: `http://localhost:8080`
- Physical device: `http://<your-computer-LAN-IP>:8080`

---

## 🛠️ Make Commands

A root [`Makefile`](Makefile) wraps the most common workflows. Run `make help`
to list everything.

```bash
make help            # list all targets
```

**Backend (Go)**

| Target            | Description                                  |
|-------------------|----------------------------------------------|
| `make setup`      | `go mod tidy` + create `server/.env`         |
| `make run`        | Run the API locally (`go run ./cmd/api`)     |
| `make build`      | Build the API binary into `server/bin/api`   |
| `make test`       | Run all Go tests                             |
| `make test-cover` | Run tests with a coverage summary            |
| `make fmt`        | Format Go code (`gofmt -w`)                  |
| `make vet`        | Static analysis (`go vet`)                   |
| `make check`      | `fmt` + `vet` + `test`                       |
| `make clean`      | Remove build artifacts                       |

**Mobile (Expo / React Native)**

| Target                 | Description                          |
|------------------------|--------------------------------------|
| `make mobile-install`  | Install npm dependencies             |
| `make mobile-start`    | Start the Expo dev server            |
| `make mobile-android`  | Run on Android device/emulator       |
| `make mobile-ios`      | Run on iOS simulator                 |
| `make mobile-typecheck`| `tsc --noEmit`                       |
| `make mobile-lint`     | Run ESLint                           |
| `make mobile-format`   | Run Prettier                         |
| `make mobile-check`    | typecheck + lint                     |

**Docker**

| Target          | Description                                   |
|-----------------|-----------------------------------------------|
| `make up`       | Start Postgres + API (builds if needed)       |
| `make down`     | Stop and remove containers                    |
| `make rebuild`  | Rebuild images from scratch and restart       |
| `make logs`     | Tail service logs                             |
| `make ps`       | Show container status                         |
| `make db-shell` | Open a `psql` shell in the DB container       |

**Everything**

| Target         | Description                                |
|----------------|--------------------------------------------|
| `make verify`  | Full local verification (backend + mobile) |

> **Windows note:** `make` isn't installed by default. Use
> [Git Bash](https://git-scm.com/downloads), WSL, or `choco install make` —
> or run the underlying commands shown in each target directly in PowerShell.

---

## 🔌 API Overview

Base path: `/api/v1`. All responses use a consistent envelope.

| Method | Path                        | Description                          | Auth |
|-------:|-----------------------------|--------------------------------------|:----:|
| POST   | `/auth/register`            | Register (email/password) → tokens   |  –   |
| POST   | `/auth/login`               | Login → tokens                       |  –   |
| POST   | `/games`                    | Create a game (color, difficulty)    | opt  |
| GET    | `/games`                    | List games                           | opt  |
| GET    | `/games/{id}`               | Get game + moves + legal moves       | opt  |
| POST   | `/games/{id}/moves`         | Submit move (UCI) → AI replies       | opt  |
| POST   | `/games/{id}/resign`        | Resign                               | opt  |
| PATCH  | `/games/{id}/difficulty`    | Change difficulty mid-game           | opt  |
| GET    | `/me`                       | Current user profile                 | yes  |
| PATCH  | `/me`                       | Update profile (partial)             | yes  |
| GET    | `/me/statistics`            | Aggregate statistics                 | yes  |
| GET    | `/ws/games/{id}`            | WebSocket game channel               |  –   |

See **[docs/API.md](docs/API.md)** for full request/response contracts.

---

## 🧪 Tests

```bash
make test         # or: cd server && go test ./...
```

Includes rules-engine tests (legal move generation, checkmate, etc.). Run
`make verify` to check the backend and mobile app together.

---

## 🧭 Roadmap / Extension Points

The codebase is intentionally structured so these can be added without major
refactors:

- **Auth**: Google Sign-In (provider field + `AuthProvider` already modeled).
- **Real-time multiplayer**: WebSocket `Hub` rooms already broadcast per game.
- **Offline sync**: settings already persist locally; mirror games to local
  storage and replay queued moves on reconnect.
- **Analysis mode**: reuse the engine pool to evaluate arbitrary FENs/PGNs.
- **Sound**: drop `.mp3` files into `mobile/src/assets/sounds` and register them
  in `utils/sound.ts` (`SOUND_SOURCES`).
- **Push notifications**: wire `expo-notifications` for multiplayer invites.

---

## 📄 License

MIT. Stockfish is GPL-licensed and used as an external process (not linked).
