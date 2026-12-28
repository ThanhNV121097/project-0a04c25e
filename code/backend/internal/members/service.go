// Package members owns accounts and sessions: sign-up, sign-in, sign-out, the
// current session, the member's own profile write and the start-up accounts.
// The member table itself is read and written by the generic collections
// handler for an Admin; everything a member does to their own row is here.
package members

import (
	"context"
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/limits"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/password"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/ratelimit"
)

const requestTimeout = 5 * time.Second

// neutral is the one sentence every sign-in refusal says.
const neutral = "The email or password is not right."

// Self is the signed-in person as the browser sees them.
type Self struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Email           string  `json:"email"`
	Role            string  `json:"role"`
	Avatar          *string `json:"avatar"`
	ReminderChannel string  `json:"reminder_channel"`
}

// Service is the accounts API over one pool.
type Service struct {
	pool    *pgxpool.Pool
	signUps *ratelimit.Limiter
	signIns *ratelimit.Limiter
}

// New builds the service; each public route has its own limiter.
func New(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, signUps: limits.SignUp(), signIns: limits.SignIn()}
}

// Register mounts the routes. They are /v1/..., the edge strips /api; the
// literal paths win over the generic /v1/{collection} patterns.
func (s *Service) Register(mux *http.ServeMux) {
	mux.Handle("POST /v1/accounts", noStore(s.signUps.WrapFunc(s.signUp)))
	mux.Handle("POST /v1/sessions", noStore(s.signIns.WrapFunc(s.signIn)))
	mux.Handle("GET /v1/sessions/current", noStore(http.HandlerFunc(s.current)))
	mux.Handle("DELETE /v1/sessions/current", noStore(http.HandlerFunc(s.signOut)))
}

// failed answers err and logs what the answer leaves out.
func failed(w http.ResponseWriter, r *http.Request, err error) {
	if e := apikit.Classify(err); e.Status >= http.StatusInternalServerError {
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path,
			"request_id", w.Header().Get(apikit.RequestIDHeader), "err", err)
	}
	apikit.Fail(w, r, err)
}

// readJSON demands application/json, then reads one object into v.
func readJSON(w http.ResponseWriter, r *http.Request, v any) *apikit.Error {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "application/json" {
		return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "Content-Type must be application/json.")
	}
	return apikit.Decode(w, r, v)
}

type querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// insertMember adds a member the way sign-up and the start-up accounts do.
// uq_members_email is the arbiter of a duplicate, not a SELECT before it.
func insertMember(ctx context.Context, q querier, name, email, hash, role string) (Self, error) {
	var self Self
	err := q.QueryRow(ctx, `
INSERT INTO members (id, position, name, email, password_hash, role, reminder_channel, joined)
VALUES (gen_random_uuid()::text, (SELECT COALESCE(max(position), -1) + 1 FROM members), $1, $2, $3, $4, 'email', $5)
RETURNING id, name, email, role, avatar, reminder_channel`,
		name, email, hash, role, bizclock.Today()).
		Scan(&self.ID, &self.Name, &self.Email, &self.Role, &self.Avatar, &self.ReminderChannel)
	return self, err
}

func insertSession(ctx context.Context, q querier, id, member string) error {
	_, err := q.Exec(ctx, `INSERT INTO sessions (id, member, expires_at) VALUES ($1, $2, now() + make_interval(secs => $3::double precision))`,
		id, member, SessionTTL.Seconds())
	return err
}

// dropSession ends one session; "" is no session.
func dropSession(ctx context.Context, q querier, id string) error {
	if id == "" {
		return nil
	}
	_, err := q.Exec(ctx, `DELETE FROM sessions WHERE id = $1`, id)
	return err
}

func isUnique(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

func emailTaken() *apikit.Error {
	return apikit.E(http.StatusConflict, apikit.CodeConflict, "That email already has an account.",
		detail("email", "EMAIL_TAKEN", "That email already has an account."))
}

func (s *Service) signUp(w http.ResponseWriter, r *http.Request) {
	var in signUpBody
	if e := readJSON(w, r, &in); e != nil {
		apikit.Write(w, r, e)
		return
	}
	if d := checkSignUp(&in); len(d) > 0 {
		apikit.Write(w, r, invalid(d))
		return
	}
	hash, err := password.Hash(in.Password)
	if err != nil {
		failed(w, r, err)
		return
	}
	value, id, err := newToken()
	if err != nil {
		failed(w, r, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	var self Self
	// One transaction: no account without its session, none after an error.
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		if self, err = insertMember(ctx, tx, in.Name, in.Email, hash, "organizer"); err != nil {
			return err
		}
		if err = insertSession(ctx, tx, id, self.ID); err != nil {
			return err
		}
		return dropSession(ctx, tx, cookieID(r))
	})
	if err != nil {
		if isUnique(err) {
			err = emailTaken()
		}
		failed(w, r, err)
		return
	}
	setCookie(w, r, value)
	w.Header().Set("Location", "/v1/members/"+self.ID)
	apikit.JSON(w, http.StatusCreated, map[string]any{"member": self})
}

var (
	dummyOnce sync.Once
	dummyHash string
)

// absentHash is what a compare runs against when there is no hash to check, so
// an unknown email costs the same time as a wrong password.
func absentHash() string {
	dummyOnce.Do(func() {
		h, err := password.Hash("no-such-account-password")
		if err != nil {
			slog.Error("could not make the comparison hash", "err", err)
		}
		dummyHash = h
	})
	return dummyHash
}

func (s *Service) signIn(w http.ResponseWriter, r *http.Request) {
	var in signInBody
	if e := readJSON(w, r, &in); e != nil {
		apikit.Write(w, r, e)
		return
	}
	if d := checkSignIn(&in); len(d) > 0 {
		apikit.Write(w, r, invalid(d))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	var self Self
	var hash *string
	err := s.pool.QueryRow(ctx, `
SELECT id, name, email, role, avatar, reminder_channel, password_hash
FROM members WHERE lower(email) = lower($1)`, in.Email).
		Scan(&self.ID, &self.Name, &self.Email, &self.Role, &self.Avatar, &self.ReminderChannel, &hash)
	found := err == nil && hash != nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		failed(w, r, err)
		return
	}
	stored := absentHash()
	if found {
		stored = *hash
	}
	// The compare always runs, so timing does not separate the cases.
	if !password.Check(stored, in.Password) || !found {
		apikit.Write(w, r, apikit.E(http.StatusUnauthorized, apikit.CodeUnauth, neutral))
		return
	}
	value, id, err := newToken()
	if err != nil {
		failed(w, r, err)
		return
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := dropSession(ctx, tx, cookieID(r)); err != nil {
			return err
		}
		return insertSession(ctx, tx, id, self.ID)
	})
	if err != nil {
		failed(w, r, err)
		return
	}
	// Housekeeping must never fail a sign-in.
	if _, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE id IN (SELECT id FROM sessions WHERE expires_at < now() LIMIT 500)`); err != nil {
		slog.Warn("could not purge expired sessions", "err", err)
	}
	setCookie(w, r, value)
	apikit.JSON(w, http.StatusOK, map[string]any{"member": self})
}

func (s *Service) current(w http.ResponseWriter, r *http.Request) {
	id := cookieID(r)
	if id == "" {
		apikit.Write(w, r, apikit.Unauthenticated())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	var self Self
	err := s.pool.QueryRow(ctx, `
SELECT m.id, m.name, m.email, m.role, m.avatar, m.reminder_channel
FROM sessions s JOIN members m ON m.id = s.member
WHERE s.id = $1 AND s.expires_at > now()`, id).
		Scan(&self.ID, &self.Name, &self.Email, &self.Role, &self.Avatar, &self.ReminderChannel)
	if errors.Is(err, pgx.ErrNoRows) {
		apikit.Write(w, r, apikit.Unauthenticated())
		return
	}
	if err != nil {
		failed(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, map[string]any{"member": self})
}

// signOut answers 204 with or without a session. A failed delete is a 500: the
// person must not be told they are signed out while the row remains.
func (s *Service) signOut(w http.ResponseWriter, r *http.Request) {
	if id := cookieID(r); id != "" {
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		if err := dropSession(ctx, s.pool, id); err != nil {
			failed(w, r, err)
			return
		}
	}
	clearCookie(w, r)
	w.WriteHeader(http.StatusNoContent)
}
