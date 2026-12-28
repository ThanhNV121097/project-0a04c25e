// Package migrate applies the SQL files in migrations/ to an empty or
// half-migrated database and remembers what it applied in schema_migrations,
// so running it again is a no-op.
//
// The runtime creates an EMPTY database and nothing else applies a schema, so
// the server calls Up before it listens.
package migrate

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// lockID serialises two servers booting against one database at once.
const lockID = 7263514

// Migration is one <version>_<name>.up.sql file.
type Migration struct {
	Version string
	SQL     string
	// Concurrent is true for a file with CREATE INDEX CONCURRENTLY: Postgres
	// refuses it inside a transaction, so such a file holds that one statement
	// and runs on its own.
	Concurrent bool
}

// List reads every .up.sql file in the root of files, in filename order.
// .down.sql files are for a human rolling back and are never applied here.
func List(files fs.FS) ([]Migration, error) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}
	var out []Migration
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".up.sql") {
			continue
		}
		body, err := fs.ReadFile(files, e.Name())
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", e.Name(), err)
		}
		out = append(out, Migration{
			Version:    strings.TrimSuffix(e.Name(), ".up.sql"),
			SQL:        string(body),
			Concurrent: strings.Contains(strings.ToUpper(string(body)), "CONCURRENTLY"),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out, nil
}

// Up applies every migration not yet recorded and returns the versions it
// applied. Each file runs in its own transaction, together with the row that
// records it, so a failure leaves nothing half-applied.
func Up(ctx context.Context, pool *pgxpool.Pool, files fs.FS) ([]string, error) {
	list, err := List(files)
	if err != nil {
		return nil, err
	}
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("connect for migrations: %w", err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", lockID); err != nil {
		return nil, fmt.Errorf("take migration lock: %w", err)
	}
	defer func() {
		// The connection goes back to the pool: the lock must not go with it.
		_, _ = conn.Exec(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock($1)", lockID)
	}()

	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version    text PRIMARY KEY,
		applied_at timestamptz NOT NULL DEFAULT now()
	)`); err != nil {
		return nil, fmt.Errorf("create schema_migrations: %w", err)
	}

	done, err := applied(ctx, conn)
	if err != nil {
		return nil, err
	}

	var ran []string
	for _, m := range list {
		if done[m.Version] {
			continue
		}
		if err := apply(ctx, conn, m); err != nil {
			return ran, fmt.Errorf("migration %s: %w", m.Version, err)
		}
		ran = append(ran, m.Version)
	}
	return ran, nil
}

func applied(ctx context.Context, conn *pgxpool.Conn) (map[string]bool, error) {
	rows, err := conn.Query(ctx, "SELECT version FROM schema_migrations")
	if err != nil {
		return nil, fmt.Errorf("read schema_migrations: %w", err)
	}
	defer rows.Close()
	done := map[string]bool{}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, fmt.Errorf("scan schema_migrations: %w", err)
		}
		done[v] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read schema_migrations: %w", err)
	}
	return done, nil
}

const record = "INSERT INTO schema_migrations (version) VALUES ($1)"

func apply(ctx context.Context, conn *pgxpool.Conn, m Migration) error {
	if m.Concurrent {
		if _, err := conn.Exec(ctx, m.SQL); err != nil {
			return err
		}
		_, err := conn.Exec(ctx, record, m.Version)
		return err
	}
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, m.SQL); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, record, m.Version)
		return err
	})
}
