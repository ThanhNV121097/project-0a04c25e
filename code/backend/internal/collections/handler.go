package collections

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/limits"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/ratelimit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/upload"
)

const requestTimeout = 5 * time.Second

// Caller is who is asking, as the session says.
type Caller struct {
	MemberID string // "" when there is no session
	Role     string // "", "organizer" or "admin"
}

func (c Caller) signedIn() bool { return c.MemberID != "" || c.Role != "" }

func (c Caller) admin() bool { return c.Role == "admin" }

// Sessions is the seam the auth story fills: the generic handler never reads a cookie.
type Sessions interface {
	// Caller returns the zero Caller (and no error) for a request with no valid
	// session; an error only for an infrastructure failure.
	Caller(r *http.Request) (Caller, error)
}

// SessionFunc makes a Sessions of a function.
type SessionFunc func(*http.Request) (Caller, error)

// Caller implements Sessions.
func (f SessionFunc) Caller(r *http.Request) (Caller, error) { return f(r) }

// NoSessions is the session check until sign-in exists: nobody is signed in, so
// every write answers 401.
type NoSessions struct{}

// Caller implements Sessions.
func (NoSessions) Caller(*http.Request) (Caller, error) { return Caller{}, nil }

// Handler serves the generic collection routes.
type Handler struct {
	Pool     *pgxpool.Pool
	Sessions Sessions
	Store    upload.Store

	// One limiter per public route, so orders do not spend the responses allowance.
	limiters map[string]*ratelimit.Limiter
}

// New builds the handler; each public collection gets its own 20-an-hour limiter.
func New(pool *pgxpool.Pool, sessions Sessions) *Handler {
	h := &Handler{Pool: pool, Sessions: sessions, Store: upload.FromEnv(), limiters: map[string]*ratelimit.Limiter{}}
	for _, c := range All {
		if c.Public {
			h.limiters[c.Name] = limits.PublicWrite()
		}
	}
	return h
}

// Register mounts the routes. They are /v1/..., the edge strips /api.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/meetup-stages", h.stages)
	mux.HandleFunc("GET /v1/{collection}", h.list)
	mux.HandleFunc("GET /v1/{collection}/{id}", h.one)
	mux.HandleFunc("POST /v1/{collection}", h.create)
	mux.HandleFunc("PUT /v1/{collection}/{id}", h.update)
	mux.HandleFunc("DELETE /v1/{collection}/{id}", h.remove)
	mux.HandleFunc("POST /v1/uploads", h.upload)
	mux.Handle("GET /v1/files/{name}", h.Store.Files())
}

// Fallback runs the generic route for one verb of one collection. A feature
// route that owns the writes of a non-Admin hands an Admin back to the registry
// through it, so the management area keeps working on the same path.
func (h *Handler) Fallback(op, collection string, w http.ResponseWriter, r *http.Request) {
	r.SetPathValue("collection", collection)
	switch op {
	case "list":
		h.list(w, r)
	case "one":
		h.one(w, r)
	case "create":
		h.create(w, r)
	case "update":
		h.update(w, r)
	case "remove":
		h.remove(w, r)
	default:
		apikit.Write(w, r, apikit.NotFound())
	}
}

func forbidden() *apikit.Error {
	return apikit.E(http.StatusForbidden, apikit.CodeDenied, "Only an Admin can do this.")
}

// querier is a pool or a transaction.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// sqlOf joins the pieces of a statement: registry identifiers and fixed text only.
func sqlOf(parts ...string) string { return strings.Join(parts, "") }

// selectFields are the fields a caller's request reads: everything for an Admin;
// otherwise the public ones, and for members also the private ones, which are
// stripped from every row but the caller's own.
func selectFields(c *Collection, caller Caller) []*Field {
	var out []*Field
	for i := range c.Fields {
		f := &c.Fields[i]
		if f.Key == "updated_at" {
			continue
		}
		if f.Private && !caller.admin() && c.Name != "members" {
			continue
		}
		out = append(out, f)
	}
	return out
}

func selectSQL(c *Collection, fields []*Field) string {
	cols := []string{`"id"`, `"created_at"`, `"updated_at"`, `"source"`}
	for _, f := range fields {
		cols = append(cols, quote(f.Key))
	}
	return sqlOf("SELECT ", strings.Join(cols, ", "), " FROM ", quote(c.Name))
}

// record is one row as the wire carries it.
func record(c *Collection, fields []*Field, vals []any, caller Caller, showAll bool) map[string]any {
	id, _ := vals[0].(string)
	rec := map[string]any{"id": id, "created_at": wire(nil, vals[1]), "updated_at": wire(nil, vals[2])}
	if s, ok := vals[3].(string); ok {
		rec["_source"] = s
	}
	own := c.Name == "members" && caller.MemberID != "" && id == caller.MemberID
	for i, f := range fields {
		if f.Private && !showAll && !caller.admin() && !own {
			continue
		}
		rec[f.Key] = wire(f, vals[i+4])
	}
	return rec
}

func wire(f *Field, v any) any {
	switch x := v.(type) {
	case nil:
		if f != nil && f.Kind == List {
			return []string{}
		}
		return nil
	case time.Time:
		return x.In(bizclock.Zone()).Format(time.RFC3339)
	case int32:
		return int64(x)
	case []any:
		out := make([]string, 0, len(x))
		for _, e := range x {
			s, _ := e.(string)
			out = append(out, s)
		}
		return out
	}
	return v
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	c := Lookup(r.PathValue("collection"))
	if c == nil {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	caller, err := h.Sessions.Caller(r)
	if err != nil {
		failed(w, r, err)
		return
	}
	if needsSession(c.Name) && !caller.signedIn() {
		apikit.Write(w, r, apikit.Unauthenticated())
		return
	}
	build := buildPlan
	if c.Name == "meetups" {
		build = func(_ *Collection, q url.Values, _ bool) (*plan, *apikit.Error) { return meetupPlan(q, caller) }
	}
	p, perr := build(c, r.URL.Query(), caller.admin())
	if perr != nil {
		apikit.Write(w, r, perr)
		return
	}
	if scopedToTheirPeople(c.Name) {
		if perr := scopeResponses(p, r.URL.Query(), caller); perr != nil {
			apikit.Write(w, r, perr)
			return
		}
	}
	fields := selectFields(c, caller)
	items := []map[string]any{}
	var total int
	// One snapshot, so total and items agree.
	err = pgx.BeginTxFunc(ctx, h.Pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, sqlOf("SELECT count(*) FROM ", quote(c.Name), p.where), p.args...).Scan(&total); err != nil {
			return err
		}
		args := append(append([]any{}, p.args...), p.limit, (p.page-1)*p.limit)
		n := len(p.args)
		stmt := sqlOf(selectSQL(c, fields), p.where, " ORDER BY ", p.order,
			" LIMIT $", itoa(n+1), " OFFSET $", itoa(n+2))
		rows, err := tx.Query(ctx, stmt, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			vals, err := rows.Values()
			if err != nil {
				return err
			}
			items = append(items, record(c, fields, vals, caller, false))
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		if c.Name == "meetups" {
			return addMeetupFields(ctx, tx, items)
		}
		return nil
	})
	if err == nil && c.Name == "responses" {
		err = addContacts(ctx, h.Pool, items, caller)
	}
	if err != nil {
		failed(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "page": p.page, "limit": p.limit})
}

func (h *Handler) one(w http.ResponseWriter, r *http.Request) {
	c := Lookup(r.PathValue("collection"))
	if c == nil {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	caller, err := h.Sessions.Caller(r)
	if err != nil {
		failed(w, r, err)
		return
	}
	if needsSession(c.Name) && !caller.signedIn() {
		apikit.Write(w, r, apikit.Unauthenticated())
		return
	}
	if scopedToTheirPeople(c.Name) {
		if err := visibleResponse(ctx, h.Pool, c.Name, r.PathValue("id"), caller); err != nil {
			failed(w, r, err)
			return
		}
	}
	rec, err := h.read(ctx, c, r.PathValue("id"), caller)
	if err == nil && c.Name == "responses" {
		err = addContacts(ctx, h.Pool, []map[string]any{rec}, caller)
	}
	if err != nil {
		failed(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, rec)
}

// fetch reads one record; pgx.ErrNoRows (a 404) when there is none.
func fetch(ctx context.Context, q querier, c *Collection, id string, caller Caller, showAll bool) (map[string]any, error) {
	fields := selectFields(c, caller)
	if showAll {
		fields = selectFields(c, Caller{Role: "admin"})
	}
	rows, err := q.Query(ctx, sqlOf(selectSQL(c, fields), ` WHERE "id" = $1`), id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, pgx.ErrNoRows
	}
	vals, err := rows.Values()
	if err != nil {
		return nil, err
	}
	return record(c, fields, vals, caller, showAll), rows.Err()
}
