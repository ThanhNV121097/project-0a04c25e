package habits

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
)

const (
	requestTimeout = 10 * time.Second
	defaultLimit   = 8
	maxLimit       = 100
	maxPage        = 1_000_000
)

// Identify answers the signed-in Member's id for a request, or "" for none. A
// guest token is not a Member, so it is never consulted.
type Identify func(r *http.Request) (string, error)

// Service serves the habits routes.
type Service struct {
	store    *Store
	identify Identify
}

// New returns a Service reading pool; identify is how it learns who is asking.
func New(pool *pgxpool.Pool, identify Identify) *Service {
	return &Service{store: NewStore(pool), identify: identify}
}

// Register mounts the two routes. They are /v1/..., the edge strips /api.
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/habits/stats", s.stats)
	mux.HandleFunc("GET /v1/habits/history", s.history)
}

// caller authenticates, then checks the query string; the answer is written
// here when either refuses. ok is false when the request is already answered.
func (s *Service) caller(w http.ResponseWriter, r *http.Request, allowed ...string) (member string, q url.Values, ok bool) {
	w.Header().Set("Cache-Control", "no-store")
	member, err := s.identify(r)
	if err != nil {
		fail(w, r, err)
		return "", nil, false
	}
	if member == "" {
		apikit.Write(w, r, apikit.Unauthenticated())
		return "", nil, false
	}
	q, err = url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		apikit.Write(w, r, apikit.Invalid(apikit.Detail{Code: "INVALID_FORMAT", Message: "The query string is not valid."}))
		return "", nil, false
	}
	var unknown []string
	for name := range q {
		if !contains(allowed, name) {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		details := make([]apikit.Detail, 0, len(unknown))
		for _, name := range unknown {
			details = append(details, apikit.Detail{Field: name, Code: "UNKNOWN_FIELD", Message: "This API does not take that parameter."})
		}
		apikit.Write(w, r, apikit.Invalid(details...))
		return "", nil, false
	}
	return member, q, true
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	if e := apikit.Classify(err); e.Status >= http.StatusInternalServerError {
		slog.Error("habits", "request_id", r.Header.Get(apikit.RequestIDHeader), "path", r.URL.Path, "err", err)
	}
	apikit.Fail(w, r, err)
}

func (s *Service) stats(w http.ResponseWriter, r *http.Request) {
	member, _, ok := s.caller(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	out, err := s.store.Stats(ctx, member)
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, out)
}

func (s *Service) history(w http.ResponseWriter, r *http.Request) {
	member, values, ok := s.caller(w, r, "page", "limit", "sort")
	if !ok {
		return
	}
	query, details := parseHistory(values)
	if len(details) > 0 {
		apikit.Write(w, r, apikit.Invalid(details...))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	out, err := s.store.History(ctx, member, query)
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, out)
}

// parseHistory validates page, limit and sort. An empty value is treated as
// absent; a limit above 100 is clamped, not refused.
func parseHistory(v url.Values) (HistoryQuery, []apikit.Detail) {
	q := HistoryQuery{Page: 1, Limit: defaultLimit, Sort: "-date"}
	var details []apikit.Detail
	bad := func(field, code, msg string) {
		details = append(details, apikit.Detail{Field: field, Code: code, Message: msg})
	}

	one := func(name string) (string, bool) {
		vals := v[name]
		if len(vals) > 1 {
			bad(name, "TOO_MANY", "Give this parameter once.")
			return "", false
		}
		if len(vals) == 0 || vals[0] == "" {
			return "", false
		}
		return vals[0], true
	}
	integer := func(name, raw string) (int64, bool) {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil && !errors.Is(err, strconv.ErrRange) {
			bad(name, "INVALID_TYPE", "Must be a whole number.")
			return 0, false
		}
		return n, true
	}

	if raw, ok := one("page"); ok {
		if n, ok := integer("page", raw); ok {
			if n < 1 || n > maxPage {
				bad("page", "OUT_OF_RANGE", "Must be between 1 and 1000000.")
			} else {
				q.Page = n
			}
		}
	}
	if raw, ok := one("limit"); ok {
		if n, ok := integer("limit", raw); ok {
			if n < 1 {
				bad("limit", "OUT_OF_RANGE", "Must be at least 1.")
			} else {
				q.Limit = min(n, maxLimit)
			}
		}
	}
	if raw, ok := one("sort"); ok {
		if _, known := historyOrder[raw]; !known || strings.TrimSpace(raw) != raw {
			bad("sort", "UNKNOWN_FIELD", "Sort by date, name or total, with a leading - for descending.")
		} else {
			q.Sort = raw
		}
	}
	return q, details
}
