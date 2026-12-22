package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Reishandy/Go-URL-Shortener/internal/store"
	"github.com/Reishandy/Go-URL-Shortener/internal/store/sqlite"
)

// TODO: Replace with git tag versioning
const version = "1.0.0"

// application holds shared dependencies injected into HTTP handlers.
type application struct {
	cfg     config
	logger  *slog.Logger
	limiter *ipLimiter
	links   store.LinkStore
	tokens  store.TokenStore
}

func main() {
	// Cancel the root context on SIGINT or SIGTERM so all subsystems shut down together.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Stdout, os.Getenv); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

// run initializes logging, database, and background workers, then blocks until shutdown completes.
func run(ctx context.Context, stdout io.Writer, getenv func(string) string) error {
	cfg, err := loadConfig(getenv)
	if err != nil {
		return err
	}

	var handler slog.Handler
	if cfg.env == "development" {
		handler = slog.NewTextHandler(stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	} else {
		handler = slog.NewJSONHandler(stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	}

	logger := slog.New(handler)

	db, err := sqlite.Open(ctx, cfg.dbPath)
	if err != nil {
		return fmt.Errorf("init database: %w", err)
	}
	defer db.Close()

	app := &application{
		cfg:     cfg,
		logger:  logger,
		limiter: newIPLimiter(ctx, cfg.rateLimitRPS, cfg.rateLimitBurst),
		links:   sqlite.NewLinkStore(db),
		tokens:  sqlite.NewTokenStore(db),
	}

	return app.serve(ctx)
}
