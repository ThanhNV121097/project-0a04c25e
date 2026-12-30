package demo

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
)

// Caller is who a request's session says is asking.
type Caller struct {
	MemberID string
	Role     string // "organizer" or "admin"
}

// Identify resolves a request to its Caller; no session is the zero Caller.
type Identify func(r *http.Request) (Caller, error)

// Service is the admin's Data panel: what the site holds, fill it with the demo
// set, clear everything but master data.
type Service struct {
	pool *pgxpool.Pool
	who  Identify
}

// New makes the service.
func New(pool *pgxpool.Pool, who Identify) *Service { return &Service{pool: pool, who: who} }

// Register mounts the three routes without the /api prefix; the edge strips it.
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/admin/demo", s.status)
	mux.HandleFunc("POST /v1/admin/demo/load", s.load)
	mux.HandleFunc("POST /v1/admin/demo/clear", s.clear)
}

// ConfirmWord is what the admin types before everything is cleared.
const ConfirmWord = "CLEAR"

const timeout = 30 * time.Second

// admin answers the request itself (and returns false) unless an admin asks.
func (s *Service) admin(w http.ResponseWriter, r *http.Request) (context.Context, context.CancelFunc, bool) {
	w.Header().Set("Cache-Control", "no-store")
	who, err := s.who(r)
	if err != nil {
		apikit.Fail(w, r, err)
		return nil, nil, false
	}
	if who.MemberID == "" {
		apikit.Write(w, r, apikit.Unauthenticated())
		return nil, nil, false
	}
	if who.Role != "admin" {
		apikit.Write(w, r, apikit.E(http.StatusForbidden, apikit.CodeDenied, "Only an admin can change the site's data."))
		return nil, nil, false
	}
	if len(r.URL.Query()) > 0 {
		apikit.Write(w, r, apikit.Invalid(apikit.Detail{Field: "query", Code: "UNKNOWN_FIELD"}))
		return nil, nil, false
	}
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	return ctx, cancel, true
}

func (s *Service) status(w http.ResponseWriter, r *http.Request) {
	ctx, cancel, ok := s.admin(w, r)
	if !ok {
		return
	}
	defer cancel()
	st, err := Counts(ctx, s.pool)
	if err != nil {
		apikit.Fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, st)
}

func (s *Service) load(w http.ResponseWriter, r *http.Request) {
	ctx, cancel, ok := s.admin(w, r)
	if !ok {
		return
	}
	defer cancel()
	rep, err := Load(ctx, s.pool)
	if errors.Is(err, ErrNoAccount) {
		apikit.Write(w, r, apikit.E(http.StatusConflict, apikit.CodeConflict, "There is no organizer or admin account to own the demo records."))
		return
	}
	if err != nil {
		apikit.Fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, rep)
}

type clearIn struct {
	Confirm string `json:"confirm"`
}

func (s *Service) clear(w http.ResponseWriter, r *http.Request) {
	ctx, cancel, ok := s.admin(w, r)
	if !ok {
		return
	}
	defer cancel()
	var in clearIn
	if e := apikit.Decode(w, r, &in); e != nil {
		apikit.Write(w, r, e)
		return
	}
	// A press is not enough for something that cannot be undone: the word is typed.
	if in.Confirm != ConfirmWord {
		apikit.Write(w, r, apikit.Invalid(apikit.Detail{Field: "confirm", Code: "INVALID", Message: "Type " + ConfirmWord + " to confirm."}))
		return
	}
	rep, err := Clear(ctx, s.pool)
	if err != nil {
		apikit.Fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, rep)
}
