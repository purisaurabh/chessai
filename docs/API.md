# ChessAI API Contracts

Base URL: `http://localhost:8080`
API prefix: `/api/v1`

## Response Envelopes

**Success**

```json
{ "success": true, "data": { } }
```

**Error**

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "password must be at least 8 characters",
    "fields": { "password": "too_short" }
  }
}
```

Error codes: `BAD_REQUEST`, `VALIDATION_ERROR`, `UNAUTHORIZED`, `FORBIDDEN`,
`NOT_FOUND`, `CONFLICT`, `UNPROCESSABLE`, `INTERNAL_ERROR`, `SERVICE_UNAVAILABLE`.

Auth: send `Authorization: Bearer <accessToken>` for protected routes.

---

## Health

`GET /health` → `{ "success": true, "data": { "status": "ok" } }`

---

## Auth

### POST `/api/v1/auth/register`

```json
{ "email": "a@b.com", "password": "supersecret", "displayName": "Magnus" }
```

→ `201`

```json
{
  "success": true,
  "data": {
    "user": { "id": "uuid", "email": "a@b.com", "displayName": "Magnus", "...": "" },
    "tokens": { "accessToken": "jwt", "refreshToken": "jwt", "expiresAt": "RFC3339" }
  }
}
```

### POST `/api/v1/auth/login`

```json
{ "email": "a@b.com", "password": "supersecret" }
```

→ `200` same shape as register.

---

## Games

### POST `/api/v1/games`

```json
{ "color": "white", "difficulty": "intermediate" }
```

- `color`: `"white" | "black"`
- `difficulty`: `"beginner" | "intermediate" | "advanced" | "expert"`

→ `201` returns a **GameView**:

```json
{
  "success": true,
  "data": {
    "game": {
      "id": "uuid",
      "humanColor": "white",
      "difficulty": "intermediate",
      "status": "active",
      "result": "in_progress",
      "fen": "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
      "pgn": "",
      "moveCount": 0,
      "turnColor": "white",
      "inCheck": false,
      "capturedByYou": [],
      "capturedByAi": [],
      "createdAt": "RFC3339",
      "updatedAt": "RFC3339"
    },
    "moves": [],
    "legalMoves": ["a2a3", "a2a4", "b2b3", "..."]
  }
}
```

If the human chose `black`, the AI's first move is already applied in the
response.

### GET `/api/v1/games/{id}`

→ `200` **GameView**.

### GET `/api/v1/games?limit=20&offset=0`

→ `200` array of **Game**.

### POST `/api/v1/games/{id}/moves`

```json
{ "move": "e2e4" }
```

`move` is UCI long algebraic notation. Promotions append the piece:
`"e7e8q"` (q/r/b/n). The server validates the move, applies it, then (if the game
is still active) responds with Stockfish's reply — all in one call.

→ `200` **GameView**. Illegal moves return `422 UNPROCESSABLE`.

### POST `/api/v1/games/{id}/resign`

→ `200` **GameView** (status `resigned`).

### PATCH `/api/v1/games/{id}/difficulty`

```json
{ "difficulty": "expert" }
```

→ `200` **GameView**.

---

## Profile & Stats (auth required)

### GET `/api/v1/me` → `200` **User**
### PATCH `/api/v1/me`

Partial update — send only the fields you want to change:

```json
{ "displayName": "GM Magnus", "theme": "dark", "defaultDifficulty": "expert" }
```

### GET `/api/v1/me/statistics`

```json
{
  "success": true,
  "data": {
    "gamesPlayed": 12, "wins": 7, "losses": 4, "draws": 1,
    "winPercentage": 58.3, "avgDurationSec": 320,
    "favoriteOpening": "", "currentStreak": 0
  }
}
```

---

## WebSocket

`GET ws://localhost:8080/ws/games/{id}`

On connect, the server pushes the current state. Client → server messages:

```json
{ "type": "move", "move": "e2e4" }
{ "type": "resign" }
{ "type": "ping" }
```

Server → client messages:

```json
{ "type": "state", "data": { /* GameView */ } }
{ "type": "error", "error": "illegal move" }
{ "type": "pong" }
```

State updates are broadcast to every client subscribed to the game (the basis
for future spectating / multiplayer).
