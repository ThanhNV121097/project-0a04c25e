// Command api is the backend's one entry point: it reads DATABASE_URL, applies
// every pending migration, then listens. /healthz answers 200 only once both
// are true.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/collections"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/migrate"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/seed"
	"github.com/ThanhNV121097/project-0a04c25e/backend/migrations"
)

func main() {
	if err := run(); err != nil {
		slog.Error("backend stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" {
		return errors.New("DATABASE_URL is not set")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()

	ran, err := migrate.Up(ctx, pool, migrations.Files)
	if err != nil {
		return err
	}
	slog.Info("migrations applied", "count", len(ran))

	// The auth story requires the demo password and swaps NoSessions for its own.
	if err := seed.Run(ctx, pool, seed.Options{DemoPassword: os.Getenv("SEED_DEMO_PASSWORD")}); err != nil {
		return err
	}

	api := collections.New(pool, collections.NoSessions{})
	srv := &http.Server{
		Addr:              ":" + port(),
		Handler:           handler(pool.Ping, api.Register),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	slog.Info("listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// connect waits for the database for up to 30 s: on a first boot it may still
// be starting when this process is.
func connect(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		err = pool.Ping(pingCtx)
		cancel()
		if err == nil {
			return pool, nil
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			pool.Close()
			return nil, fmt.Errorf("database is not reachable: %w", err)
		}
		time.Sleep(time.Second)
	}
}

// port is $PORT, else $APP_PORT, else 8080.
func port() string {
	for _, k := range []string{"PORT", "APP_PORT"} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return "8080"
}

// handler is the whole server. Routes are /v1/...; the edge strips /api.
// routes registers the story routes on the mux; nil registers none.
func handler(ping func(context.Context) error, routes func(*http.ServeMux)) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /healthz", apikit.Health(ping))
	if routes != nil {
		routes(mux)
	}
	return apikit.RequestID(apikit.PathGuard(mux))
}
