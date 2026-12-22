package main

import (
	"context"
	"fmt"
	"html/template"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/Reishandy/Go-URL-Shortener/internal/store"
	"github.com/Reishandy/Go-URL-Shortener/internal/store/sqlite"
)

// version is set at build time via -ldflags "-X main.version=...".
// When unset, buildVersion falls back to Go's embedded VCS build info.
var version string

// application holds shared dependencies injected into HTTP handlers.
type application struct {
	cfg       config
	version   string
	logger    *slog.Logger
	limiter   *ipLimiter
	links     store.LinkStore
	tokens    store.TokenStore
	templates map[string]*template.Template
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

	templates, err := newTemplateCache()
	if err != nil {
		return fmt.Errorf("init templates: %w", err)
	}

	app := &application{
		cfg:       cfg,
		version:   buildVersion(),
		logger:    logger,
		limiter:   newIPLimiter(ctx, cfg.rateLimitRPS, cfg.rateLimitBurst),
		links:     sqlite.NewLinkStore(db),
		tokens:    sqlite.NewTokenStore(db),
		templates: templates,
	}

	return app.serve(ctx)
}

// buildVersion sets build version from -ldflags "-X main.version=...".
func buildVersion() string {
	if v := strings.TrimSpace(version); v != "" {
		return v
	}

	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}

	if info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}

	var rev string
	var modified bool
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			modified = s.Value == "true"
		}
	}

	if rev != "" {
		if len(rev) > 7 {
			rev = rev[:7]
		}
		if modified {
			rev += "-dirty"
		}
		return rev
	}

	return "dev"
}
