// Package seed loads the records of Options.Files into an empty database, once.
// Production's files are the banks only; tests pass the design's examples. It is
// not a migration: it hashes a password, prices orders from the menu and derives
// roles, and a schema rollback must never have to un-seed.
package seed

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/collections"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/password"
	seeddata "github.com/ThanhNV121097/project-0a04c25e/backend/seed"
)

// name is the seed_runs row that says the data has been loaded: a record the owner
// deletes afterwards is not brought back by the next boot.
const name = "site-data"

// adminID is the seeded member who is the Admin.
const adminID = "m-minh"

// Options are what the environment gives the seed.
type Options struct {
	// DemoPassword is given to every seeded member; empty leaves their password unset,
	// so none of them can sign in. Only read when Files holds members.json.
	DemoPassword string
	// RequirePassword refuses to run, and writes nothing, without a DemoPassword —
	// when Files holds members.json.
	RequirePassword bool
	// Files holds <collection>.json; nil is the production seed, seeddata.Files. A
	// collection with no file here is left empty.
	Files fs.FS
}

// Run loads every record of every collection file in one transaction, unless an
// earlier boot already did.
func Run(ctx context.Context, pool *pgxpool.Pool, opts Options) error {
	var done bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM seed_runs WHERE name = $1)`, name).Scan(&done); err != nil {
		return fmt.Errorf("read seed_runs: %w", err)
	}
	if done {
		return nil
	}
	files := opts.Files
	if files == nil {
		files = seeddata.Files
	}
	var hash any
	if _, err := fs.Stat(files, "members.json"); err == nil {
		if opts.RequirePassword && opts.DemoPassword == "" {
			return errors.New("SEED_DEMO_PASSWORD is not set")
		}
		if opts.DemoPassword != "" {
			h, err := password.Hash(opts.DemoPassword)
			if err != nil {
				return fmt.Errorf("hash SEED_DEMO_PASSWORD: %w", err)
			}
			hash = h
		} else {
			slog.Warn("SEED_DEMO_PASSWORD is not set: seeded members have no password and cannot sign in")
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("read members.json: %w", err)
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO seed_runs (name) VALUES ($1) ON CONFLICT DO NOTHING`, name)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		for _, c := range collections.All {
			if err := load(ctx, tx, files, c, hash); err != nil {
				return fmt.Errorf("seed %s: %w", c.Name, err)
			}
		}
		return nil
	})
}

func load(ctx context.Context, tx pgx.Tx, files fs.FS, c *collections.Collection, hash any) error {
	raw, err := fs.ReadFile(files, c.Name+".json")
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var records []map[string]any
	if err := dec.Decode(&records); err != nil {
		return err
	}
	for i, rec := range records {
		updated := bizclock.Now()
		if s, ok := rec["updated_at"].(string); ok {
			if updated, err = time.Parse(time.RFC3339, s); err != nil {
				return fmt.Errorf("%v: updated_at: %w", rec["id"], err)
			}
		}
		var source any
		if s, ok := rec["_source"].(string); ok {
			source = s
		}
		cols := []string{"id", "position", "source", "created_at", "updated_at"}
		args := []any{rec["id"], i, source, updated, updated}
		for j := range c.Fields {
			f := &c.Fields[j]
			v, ok := rec[f.Key]
			if !ok || f.Key == "updated_at" {
				continue
			}
			val, err := native(f, v)
			if err != nil {
				return fmt.Errorf("%v: %s: %w", rec["id"], f.Key, err)
			}
			cols = append(cols, f.Key)
			args = append(args, val)
		}
		switch c.Name {
		case "members":
			role := "organizer"
			if rec["id"] == adminID {
				role = "admin"
			}
			cols = append(cols, "role", "password_hash")
			args = append(args, role, hash)
		case "orders":
			amount, err := price(ctx, tx, rec)
			if err != nil {
				return fmt.Errorf("%v: %w", rec["id"], err)
			}
			cols = append(cols, "amount")
			args = append(args, amount)
		}
		marks := make([]string, len(cols))
		quoted := make([]string, len(cols))
		for k, col := range cols {
			quoted[k] = `"` + col + `"`
			marks[k] = "$" + strconv.Itoa(k+1)
		}
		stmt := strings.Join([]string{`INSERT INTO "`, c.Name, `" (`, strings.Join(quoted, ", "), `) VALUES (`, strings.Join(marks, ", "), `)`}, "")
		if _, err := tx.Exec(ctx, stmt, args...); err != nil {
			return fmt.Errorf("%v: %w", rec["id"], err)
		}
	}
	return nil
}

// price is an order line's total: the chosen size's price times qty, from the
// menu rows inserted just before.
func price(ctx context.Context, tx pgx.Tx, rec map[string]any) (int64, error) {
	var priceM int64
	var priceL *int64
	if err := tx.QueryRow(ctx, `SELECT price_m, price_l FROM menu_items WHERE id = $1`, rec["item"]).Scan(&priceM, &priceL); err != nil {
		return 0, err
	}
	qty := int64(1)
	if n, ok := rec["qty"].(json.Number); ok {
		var err error
		if qty, err = n.Int64(); err != nil || qty < 1 {
			return 0, fmt.Errorf("qty %v is not a whole number from 1", n)
		}
	}
	amount := priceM
	if rec["size"] == "L" && priceL != nil {
		amount = *priceL
	}
	return amount * qty, nil
}

// native is a decoded JSON value as the column takes it.
func native(f *collections.Field, v any) (any, error) {
	switch f.Kind {
	case collections.Int, collections.Money:
		n, ok := v.(json.Number)
		if !ok {
			return nil, fmt.Errorf("want a number, got %T", v)
		}
		return n.Int64()
	case collections.Bool:
		b, ok := v.(bool)
		if !ok {
			return nil, fmt.Errorf("want true or false, got %T", v)
		}
		return b, nil
	case collections.List:
		items, ok := v.([]any)
		if !ok {
			return nil, fmt.Errorf("want a list, got %T", v)
		}
		out := make([]string, 0, len(items))
		for _, it := range items {
			s, ok := it.(string)
			if !ok {
				return nil, fmt.Errorf("want text in a list, got %T", it)
			}
			out = append(out, s)
		}
		return out, nil
	case collections.Instant:
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("want a time, got %T", v)
		}
		return time.Parse(time.RFC3339, s)
	}
	s, ok := v.(string)
	if !ok {
		return nil, fmt.Errorf("want text, got %T", v)
	}
	return s, nil
}
