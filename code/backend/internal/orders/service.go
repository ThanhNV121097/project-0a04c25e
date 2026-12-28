// Package orders owns the drink lines of a meetup and the menu a café offers:
// a person adds, changes and removes only their own lines until the organizer
// locks the orders, the organizer reads the totals and may add a drink to a
// café they added. The tables are orders and menu_items; the one meetups row it
// writes is the lock (and the stage that goes with it).
//
// An Admin is handed back to the generic collection routes on the same paths,
// so the management area keeps working.
package orders

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/limits"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/ratelimit"
)

const requestTimeout = 5 * time.Second

// lockedMessage is the sentence the SRS prints; the page shows it as sent.
const lockedMessage = "Orders are locked. Ask the organizer if something has to change."

// Caller is who the session cookie says is asking; the zero Caller is nobody.
type Caller struct {
	MemberID string
	Role     string // "", "organizer" or "admin"
}

func (c Caller) signedIn() bool { return c.MemberID != "" || c.Role != "" }

func (c Caller) admin() bool { return c.Role == "admin" }

// Identify resolves the session cookie of a request; an error only for an
// infrastructure failure.
type Identify func(r *http.Request) (Caller, error)

// Generic is the registry's handler, which answers an Admin on the same paths.
type Generic interface {
	Fallback(op, collection string, w http.ResponseWriter, r *http.Request)
}

// Service is the drinks API over one pool.
type Service struct {
	pool     *pgxpool.Pool
	identify Identify
	generic  Generic
	creates  *ratelimit.Limiter
}

// New builds the service; a create with no session has its own limiter.
func New(pool *pgxpool.Pool, identify Identify, generic Generic) *Service {
	return &Service{pool: pool, identify: identify, generic: generic, creates: limits.PublicWrite()}
}

// Register mounts the routes. They are /v1/..., the edge strips /api; each
// literal path wins over the generic /v1/{collection} patterns.
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/orders", s.list)
	mux.HandleFunc("GET /v1/orders/{id}", s.one)
	mux.HandleFunc("POST /v1/orders", s.create)
	mux.HandleFunc("PUT /v1/orders/{id}", s.update)
	mux.HandleFunc("DELETE /v1/orders/{id}", s.remove)
	mux.HandleFunc("GET /v1/meetups/{id}/order-summary", s.summary)
	mux.HandleFunc("POST /v1/meetups/{id}/order-lock", s.lock)
	mux.HandleFunc("POST /v1/menu_items", s.addMenuItem)
}

// failed answers err and logs what the answer leaves out.
func failed(w http.ResponseWriter, r *http.Request, err error) {
	if e := apikit.Classify(err); e.Status >= http.StatusInternalServerError {
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path,
			"request_id", w.Header().Get(apikit.RequestIDHeader), "err", err)
	}
	apikit.Fail(w, r, err)
}

func detail(field, code, msg string) apikit.Detail {
	return apikit.Detail{Field: field, Code: code, Message: msg}
}

// invalid is the 422 of values that break a rule; one problem names its field.
func invalid(details ...apikit.Detail) *apikit.Error {
	if len(details) == 1 && details[0].Field != "" {
		return apikit.E(http.StatusUnprocessableEntity, apikit.CodeValidation, details[0].Field+": "+details[0].Message, details...)
	}
	return apikit.Invalid(details...)
}

func errLocked() *apikit.Error {
	return apikit.E(http.StatusConflict, apikit.CodeConflict, lockedMessage, apikit.Detail{Code: "ORDERS_LOCKED", Message: lockedMessage})
}

func errNoVenue() *apikit.Error {
	const msg = "Lock the time and café on the Survey page first."
	return apikit.E(http.StatusConflict, apikit.CodeConflict, msg, apikit.Detail{Code: "VENUE_NOT_LOCKED", Message: msg})
}

func errNotGoing() *apikit.Error {
	const msg = "Only people who are Going can order."
	return apikit.E(http.StatusForbidden, apikit.CodeDenied, msg, apikit.Detail{Code: "NOT_GOING", Message: msg})
}

func errDenied(msg string) *apikit.Error {
	return apikit.E(http.StatusForbidden, apikit.CodeDenied, msg)
}

// guest is the response a personal token belongs to.
type guest struct {
	ResponseID string
	Meetup     string
	Name       string
}

// actor is who is asking: a guest by personal token, else a member by session.
type actor struct {
	caller Caller
	guest  *guest
	token  bool // a token was sent, whether or not it matched
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// who reads the identity of a request: X-Guest-Token first (a token that matches
// nothing is still "a token was sent"), else the session.
func (s *Service) who(ctx context.Context, r *http.Request) (actor, error) {
	if token := strings.TrimSpace(r.Header.Get("X-Guest-Token")); token != "" {
		a := actor{token: true}
		if len(token) > 200 {
			return a, nil
		}
		var g guest
		err := s.pool.QueryRow(ctx, `SELECT id, meetup, name FROM responses WHERE token_hash = $1`, hashToken(token)).
			Scan(&g.ResponseID, &g.Meetup, &g.Name)
		switch {
		case err == nil:
			a.guest = &g
		case !errors.Is(err, pgx.ErrNoRows):
			return a, err
		}
		return a, nil
	}
	c, err := s.identify(r)
	return actor{caller: c}, err
}

// known is whether the request names anybody who exists.
func (a actor) known() bool { return a.guest != nil || a.caller.signedIn() }

// admin is an Admin session with no guest token.
func (a actor) admin() bool { return !a.token && a.caller.admin() }

// authenticate answers 401 for nobody and 403 for a token that matches no
// answer, and says whether the request may go on. Reads treat a token that
// matches nothing as nobody (401); writes refuse it.
func (a actor) authenticate(w http.ResponseWriter, r *http.Request, write bool) bool {
	switch {
	case a.token && a.guest == nil && write:
		apikit.Write(w, r, errDenied("This personal link is not valid."))
	case !a.known():
		apikit.Write(w, r, apikit.Unauthenticated())
	default:
		return true
	}
	return false
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// takesPart reports whether the actor may read the meetup: an Admin, the guest
// whose answer is in it, the organizer, or a member with an answer there.
func (a actor) takesPart(ctx context.Context, q querier, meetup, organizer string) (bool, error) {
	switch {
	case a.admin():
		return true, nil
	case a.guest != nil:
		return a.guest.Meetup == meetup, nil
	case a.caller.MemberID == "":
		return false, nil
	case a.caller.MemberID == organizer:
		return true, nil
	}
	var yes bool
	err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM responses WHERE meetup = $1 AND member = $2)`, meetup, a.caller.MemberID).Scan(&yes)
	return yes, err
}

// jsonBody demands application/json before the body is read.
func jsonBody(w http.ResponseWriter, r *http.Request, v any) *apikit.Error {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "application/json" {
		return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "Content-Type must be application/json.")
	}
	return apikit.Decode(w, r, v)
}

// retry runs fn, and once more when Postgres chose it as a deadlock victim.
func retry(fn func() error) error {
	err := fn()
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "40P01" {
		return fn()
	}
	return err
}

func wire(t time.Time) string { return t.In(bizclock.Zone()).Format(time.RFC3339) }
