// Package overview serves the two read-only figure endpoints of the dashboard
// (docs/architecture/services.md §3.19):
//
//	GET /v1/overview        the signed-in organizer's own meetups (OVER-001, OVER-002)
//	GET /v1/admin/overview  the whole platform, Admin only (OVER-003)
//
// Nothing is stored twice: every figure is worked out from meetups, responses,
// orders, payments and members at request time, inside one read-only snapshot
// so the figures of one answer agree with each other. Neither endpoint takes a
// member id; the scope is the session's member, never a client field.
package overview

import (
	"context"
	"log/slog"
	"net/http"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
)

// Caller is who a request's session says is asking. The zero Caller is an
// anonymous request; the role is the member's current one.
type Caller struct {
	MemberID string
	Role     string // "organizer" or "admin"
}

// Identify resolves a request to its Caller. No session is the zero Caller and
// no error; a database failure is an error, never a quiet downgrade.
type Identify func(r *http.Request) (Caller, error)

// queryTimeout bounds one request's reads (services.md §5).
const queryTimeout = 5 * time.Second

// Service answers the figure endpoints.
type Service struct {
	pool *pgxpool.Pool
	who  Identify
	now  func() time.Time
}

// New makes the service. who is the project's session lookup.
func New(pool *pgxpool.Pool, who Identify) *Service {
	return &Service{pool: pool, who: who, now: bizclock.Now}
}

// Register mounts both routes without the /api prefix; the edge strips it.
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/overview", s.organizer)
	mux.HandleFunc("GET /v1/admin/overview", s.admin)
}

func (s *Service) organizer(w http.ResponseWriter, r *http.Request) {
	who, ok := s.caller(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), queryTimeout)
	defer cancel()
	out, err := s.organizerFigures(ctx, who.MemberID, bizclock.Day(s.now()))
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, out)
}

func (s *Service) admin(w http.ResponseWriter, r *http.Request) {
	who, ok := s.caller(w, r)
	if !ok {
		return
	}
	if who.Role != "admin" {
		apikit.Write(w, r, apikit.E(http.StatusForbidden, apikit.CodeDenied, "Only an admin can see the platform figures."))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), queryTimeout)
	defer cancel()
	out, err := s.platformFigures(ctx, s.now())
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, out)
}

// caller answers the request itself (and returns false) when it has no session
// or carries a query field neither endpoint defines.
func (s *Service) caller(w http.ResponseWriter, r *http.Request) (Caller, bool) {
	w.Header().Set("Cache-Control", "no-store")
	who, err := s.who(r)
	if err != nil {
		fail(w, r, err)
		return Caller{}, false
	}
	if who.MemberID == "" {
		apikit.Write(w, r, apikit.Unauthenticated())
		return Caller{}, false
	}
	if q := r.URL.Query(); len(q) > 0 {
		fields := make([]string, 0, len(q))
		for k := range q {
			fields = append(fields, k)
		}
		sort.Strings(fields)
		apikit.Write(w, r, apikit.E(http.StatusBadRequest, apikit.CodeMalformed,
			"The request carries a field this API does not take.",
			apikit.Detail{Field: fields[0], Code: "UNKNOWN_FIELD"}))
		return Caller{}, false
	}
	return who, true
}

// fail logs what the answer must not carry, then answers by the contract:
// a refused connection 503, anything else 500 INTERNAL.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "overview figures failed", "err", err, "request_id", r.Header.Get(apikit.RequestIDHeader))
	apikit.Fail(w, r, err)
}

// snapshot opens one read-only transaction at REPEATABLE READ: every query of
// an answer sees the same records.
func (s *Service) snapshot(ctx context.Context) (pgx.Tx, error) {
	return s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
}

// percent is round(n ÷ of × 100), half up, and 0 when of is 0: no division by zero.
func percent(n, of int64) int {
	if of <= 0 {
		return 0
	}
	return int((200*n + of) / (2 * of))
}

// stages are the five meetup stages; every stage count carries all of them.
var stages = []string{"surveying", "locked", "ordering", "split", "settled"}

func emptyStages() map[string]int {
	out := make(map[string]int, len(stages))
	for _, s := range stages {
		out[s] = 0
	}
	return out
}

// stageCounts reads count(*) per status of the rows the query selects.
func stageCounts(ctx context.Context, tx pgx.Tx, query string, args ...any) (map[string]int, error) {
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := emptyStages()
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			return nil, err
		}
		out[status] = n
	}
	return out, rows.Err()
}
