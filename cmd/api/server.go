package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"
)

const handlerTimeoutSecond = 3 * time.Second

// newHTTPServer builds an http.Server with explicit timeouts and signal-bound BaseContext.
func (app *application) newHTTPServer(ctx context.Context) *http.Server {
	return &http.Server{
		Addr:              app.cfg.addr,
		Handler:           app.routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MiB
		BaseContext: func(_ net.Listener) context.Context {
			return ctx
		},
		ErrorLog: slog.NewLogLogger(app.logger.Handler(), slog.LevelError),
	}
}

// serve starts the HTTP server and drains active requests for up to 15s when ctx is canceled.
func (app *application) serve(ctx context.Context) error {
	srv := app.newHTTPServer(ctx)

	shutdownErr := make(chan error, 1)
	go func() {
		<-ctx.Done()
		app.logger.Info("shutting down server")

		// Use a fresh context so Shutdown has a bounded 15s grace window after ctx cancels.
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		shutdownErr <- srv.Shutdown(shutdownCtx)
	}()

	app.logger.Info("starting server", "addr", srv.Addr, "env", app.cfg.env)

	err := srv.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	if err := <-shutdownErr; err != nil {
		return err
	}

	app.logger.Info("stopped server", "addr", srv.Addr)
	return nil
}
