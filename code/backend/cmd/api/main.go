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
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/billing"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/collections"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/demo"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/habits"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/invites"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/meetups"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/members"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/migrate"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/orders"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/overview"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/responses"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/seed"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/survey"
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

	// A seed that is about to run is refused without the demo password, so no
	// seeded member is ever left without one.
	if err := seed.Run(ctx, pool, seed.Options{DemoPassword: os.Getenv("SEED_DEMO_PASSWORD"), RequirePassword: true}); err != nil {
		return err
	}
	if err := members.EnsureFromEnv(ctx, pool, "admin", "Admin", "ADMIN_EMAIL", "ADMIN_PASSWORD"); err != nil {
		return err
	}
	if err := members.EnsureFromEnv(ctx, pool, "organizer", "Organizer", "ORGANIZER_EMAIL", "ORGANIZER_PASSWORD"); err != nil {
		return err
	}

	// The made-up records every screen shows, owned by the accounts above: once,
	// at the first start after this ships. Clear all data (the admin's Data
	// panel) removes them, and a restart does not bring them back.
	if err := demo.Seed(ctx, pool); err != nil {
		return err
	}

	accounts := members.New(pool)
	sessions := collections.SessionFunc(func(r *http.Request) (collections.Caller, error) {
		who, err := accounts.Identify(r)
		return collections.Caller{MemberID: who.MemberID, Role: who.Role}, err
	})
	api := collections.New(pool, sessions)
	organizing := meetups.New(pool, sessions, api)
	bills := billing.New(pool, func(r *http.Request) (billing.Caller, error) {
		who, err := accounts.Identify(r)
		return billing.Caller{MemberID: who.MemberID, Role: who.Role}, err
	}, accounts.BankOf)
	figures := overview.New(pool, func(r *http.Request) (overview.Caller, error) {
		who, err := accounts.Identify(r)
		return overview.Caller{MemberID: who.MemberID, Role: who.Role}, err
	})
	surveys := survey.New(pool, func(r *http.Request) (survey.Identity, error) {
		who, err := accounts.Identify(r)
		return survey.Identity{MemberID: who.MemberID, Role: who.Role}, err
	})
	habitFigures := habits.New(pool, func(r *http.Request) (string, error) {
		who, err := accounts.Identify(r)
		return who.MemberID, err
	})
	answers := responses.New(pool, sessions, api)
	invite := invites.New(pool, sessions)
	drinks := orders.New(pool, func(r *http.Request) (orders.Caller, error) {
		who, err := accounts.Identify(r)
		return orders.Caller{MemberID: who.MemberID, Role: who.Role}, err
	}, api)
	data := demo.New(pool, func(r *http.Request) (demo.Caller, error) {
		who, err := accounts.Identify(r)
		return demo.Caller{MemberID: who.MemberID, Role: who.Role}, err
	})
	routes := func(mux *http.ServeMux) {
		accounts.Register(mux)
		data.Register(mux)
		figures.Register(mux)
		surveys.Register(mux)
		api.Register(mux)
		organizing.Register(mux)
		bills.Register(mux)
		habitFigures.Register(mux)
		answers.Register(mux)
		invite.Register(mux)
		drinks.Register(mux)
	}
	srv := &http.Server{
		Addr:              ":" + port(),
		Handler:           handler(pool.Ping, routes, accounts.Guard),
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
// routes registers the story routes on the mux; nil registers none. guard, when
// not nil, wraps the mux inside the path guard.
func handler(ping func(context.Context) error, routes func(*http.ServeMux), guard func(http.Handler) http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /healthz", apikit.Health(ping))
	if routes != nil {
		routes(mux)
	}
	var inner http.Handler = mux
	if guard != nil {
		inner = guard(mux)
	}
	return apikit.RequestID(apikit.PathGuard(inner))
}
