# syntax=docker/dockerfile:1

# ---- Build stage ----
FROM golang:1.26-bookworm AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# ---- Runtime stage ----
# Debian slim ships Stockfish in its repositories, so the engine binary is free
# and bundled directly into the image (no paid APIs / external services).
FROM debian:bookworm-slim AS runtime
RUN apt-get update \
    && apt-get install -y --no-install-recommends stockfish ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# The Debian package installs the binary at /usr/games/stockfish.
ENV STOCKFISH_PATH=/usr/games/stockfish
ENV APP_ENV=production

WORKDIR /app
COPY --from=build /out/api /app/api

EXPOSE 8080
USER nobody
ENTRYPOINT ["/app/api"]
