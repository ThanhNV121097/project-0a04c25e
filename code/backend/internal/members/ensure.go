package members

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/password"
)

// Spec is a starting account the environment asks for.
type Spec struct {
	Email, Password, Role, Name string
}

// EnsureFromEnv makes the account named by a pair of environment variables
// (ADMIN_EMAIL/ADMIN_PASSWORD, ORGANIZER_EMAIL/ORGANIZER_PASSWORD). A pair with
// either value empty is skipped. A value the account cannot have stops the
// boot, naming the variable and never its value.
func EnsureFromEnv(ctx context.Context, pool *pgxpool.Pool, role, name, emailVar, passwordVar string) error {
	spec := Spec{
		Email: strings.TrimSpace(os.Getenv(emailVar)), Password: os.Getenv(passwordVar), Role: role, Name: name,
	}
	if spec.Email == "" || spec.Password == "" {
		return nil
	}
	if utf8.RuneCountInString(spec.Email) > maxEmail || !validEmail(spec.Email) {
		return fmt.Errorf("%s is not a valid email address", emailVar)
	}
	if err := EnsureAccount(ctx, pool, spec); err != nil {
		if errors.Is(err, password.ErrTooShort) || errors.Is(err, password.ErrTooLong) {
			return fmt.Errorf("%s: %w", passwordVar, err)
		}
		return fmt.Errorf("ensure the %s account: %w", role, err)
	}
	return nil
}

// EnsureAccount creates the account when its email is new, or brings an
// existing one to the Spec's role and password. It never demotes another
// account, and a password that already verifies is not re-hashed, so a restart
// signs nobody out.
func EnsureAccount(ctx context.Context, pool *pgxpool.Pool, spec Spec) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var id, role string
		var hash *string
		err := tx.QueryRow(ctx, `SELECT id, role, password_hash FROM members WHERE lower(email) = lower($1) FOR UPDATE`, spec.Email).
			Scan(&id, &role, &hash)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			h, err := password.Hash(spec.Password)
			if err != nil {
				return err
			}
			_, err = insertMember(ctx, tx, spec.Name, spec.Email, h, spec.Role)
			return err
		case err != nil:
			return err
		}
		stale := hash == nil || !password.Check(*hash, spec.Password)
		if !stale && role == spec.Role {
			return nil
		}
		if stale {
			h, err := password.Hash(spec.Password)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE members SET role = $2, password_hash = $3, updated_at = now() WHERE id = $1`, id, spec.Role, h); err != nil {
				return err
			}
		} else if _, err := tx.Exec(ctx, `UPDATE members SET role = $2, updated_at = now() WHERE id = $1`, id, spec.Role); err != nil {
			return err
		}
		slog.Info("starting account updated", "role", spec.Role)
		_, err = tx.Exec(ctx, `DELETE FROM sessions WHERE member = $1`, id)
		return err
	})
}
