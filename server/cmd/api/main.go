// Command api is the Chess AI backend HTTP/WebSocket server entrypoint.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/chessai/backend/internal/config"
	"github.com/chessai/backend/internal/repository/postgres"
	"github.com/chessai/backend/internal/service"
	"github.com/chessai/backend/internal/service/engine"
	apihttp "github.com/chessai/backend/internal/transport/http"
	"github.com/chessai/backend/internal/transport/http/ws"
	"github.com/chessai/backend/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		// run() logs details; this is the last-resort exit path.
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		// Logger not yet built; use a temporary one.
		logger.New("development").Error("config load failed", "error", err)
		return err
	}

	log := logger.New(cfg.Env)
	log.Info("starting chess-ai backend", "env", cfg.Env, "port", cfg.HTTP.Port)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Database.
	pool, err := postgres.Connect(ctx, cfg.Database)
	if err != nil {
		log.Error("database connect failed", "error", err)
		return err
	}
	defer pool.Close()

	if err := postgres.Migrate(ctx, pool); err != nil {
		log.Error("migrations failed", "error", err)
		return err
	}
	log.Info("database ready, migrations applied")

	// Stockfish engine pool.
	enginePool, err := engine.NewPool(ctx, cfg.Stockfish.PoolSize, cfg.Stockfish.MoveTimeout, engine.Options{
		BinaryPath: cfg.Stockfish.BinaryPath,
		Threads:    cfg.Stockfish.Threads,
		HashMB:     cfg.Stockfish.HashMB,
	})
	if err != nil {
		log.Error("stockfish pool init failed", "error", err, "binary", cfg.Stockfish.BinaryPath)
		return err
	}
	defer enginePool.Close()
	log.Info("stockfish engine pool ready", "size", cfg.Stockfish.PoolSize)

	// Repositories + services.
	gameRepo := postgres.NewGameRepo(pool)
	userRepo := postgres.NewUserRepo(pool)

	authSvc := service.NewAuthService(userRepo, cfg.JWT)
	gameSvc := service.NewGameService(gameRepo, enginePool)
	userSvc := service.NewUserService(userRepo)

	hub := ws.NewHub()

	router := apihttp.NewRouter(apihttp.Deps{
		Cfg:    cfg,
		Logger: log,
		Auth:   authSvc,
		Games:  gameSvc,
		Users:  userSvc,
		Hub:    hub,
	})

	srv := &http.Server{
		Addr:         ":" + cfg.HTTP.Port,
		Handler:      router,
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Info("http server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		log.Error("server error", "error", err)
		return err
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", "error", err)
		return err
	}
	log.Info("server stopped cleanly")
	return nil
}
