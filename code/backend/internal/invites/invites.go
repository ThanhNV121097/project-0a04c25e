// Package invites serves what the invite page needs in one read, and the
// organizer's reminder schedule. The code in the link is the capability: nobody
// signs in to open it, and the caller's own answer is found by their token or
// their session, never by anything they name.
package invites

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/collections"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/responses"
)

const requestTimeout = 5 * time.Second

// Service is the invite and reminder reads over one pool.
type Service struct {
	pool     *pgxpool.Pool
	sessions collections.Sessions
}

// New builds the service.
func New(pool *pgxpool.Pool, sessions collections.Sessions) *Service {
	return &Service{pool: pool, sessions: sessions}
}

// Register mounts the routes: /v1/..., the edge strips /api.
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/invites/{code}", s.invite)
	// The edge decodes %2F before forwarding, so a code with an encoded slash
	// arrives as extra segments; answer it in the project's envelope, not ServeMux's text 404.
	mux.HandleFunc("GET /v1/invites/{code}/{rest...}", func(w http.ResponseWriter, r *http.Request) {
		apikit.Write(w, r, apikit.NotFound())
	})
	mux.HandleFunc("GET /v1/meetups/{id}/reminders", s.reminders)
}

func failed(w http.ResponseWriter, r *http.Request, err error) {
	if e := apikit.Classify(err); e.Status >= http.StatusInternalServerError {
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path,
			"request_id", w.Header().Get(apikit.RequestIDHeader), "err", err)
	}
	apikit.Fail(w, r, err)
}

const selectInvite = `
SELECT m.id, m.name, m.description, m.status, o.name, m.slots, m.chosen_slot, m.orders_locked, m.paid_by,
       v.id, v.name, v.area
FROM meetups m
JOIN members o ON o.id = m.organizer
LEFT JOIN venues v ON v.id = m.venue
WHERE m.invite_code = $1`

func (s *Service) invite(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if !responses.ValidCode(code) {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	token := responses.TokenOf(r)
	member := ""
	if token == "" {
		caller, err := s.sessions.Caller(r)
		if err != nil {
			failed(w, r, err)
			return
		}
		member = caller.MemberID
	}

	var id, name, desc, status, organizer string
	var slots []string
	var chosen, paidBy, venueID, venueName, venueArea *string
	var locked bool
	if err := s.pool.QueryRow(ctx, selectInvite, code).Scan(&id, &name, &desc, &status, &organizer, &slots, &chosen,
		&locked, &paidBy, &venueID, &venueName, &venueArea); err != nil {
		failed(w, r, err)
		return
	}
	if slots == nil {
		slots = []string{}
	}
	out := map[string]any{
		"meetup": map[string]any{
			"id": id, "name": name, "description": desc, "status": status, "organizer_name": organizer,
			"slots": slots, "chosen_slot": chosen, "orders_locked": locked,
		},
		"venue": nil,
		"menu":  []map[string]any{},
	}
	if venueID != nil {
		out["venue"] = map[string]any{"id": *venueID, "name": deref(venueName), "area": deref(venueArea)}
		menu, err := menuOf(ctx, s.pool, *venueID)
		if err != nil {
			failed(w, r, err)
			return
		}
		out["menu"] = menu
	}
	me, err := s.mine(ctx, id, token, member)
	if err != nil {
		failed(w, r, err)
		return
	}
	out["me"] = me

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Vary", "Cookie, X-Guest-Token")
	apikit.JSON(w, http.StatusOK, out)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func menuOf(ctx context.Context, q interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}, venue string) ([]map[string]any, error) {
	rows, err := q.Query(ctx, `SELECT id, venue, name, kind, price_m, price_l FROM menu_items WHERE venue = $1 ORDER BY position, id`, venue)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, v, name, kind string
		var pm int64
		var pl *int64
		if err := rows.Scan(&id, &v, &name, &kind, &pm, &pl); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"id": id, "venue": v, "name": name, "kind": kind, "price_m": pm, "price_l": pl})
	}
	return out, rows.Err()
}

const selectOrders = `
SELECT id, meetup, member, name, item, size, sugar, ice, note, qty, amount FROM orders
WHERE meetup = $1 AND (response = $2 OR ($3::text IS NOT NULL AND member = $3))
ORDER BY position, id`

const selectPayment = `
SELECT p.id, p.amount, p.status, COALESCE(pm.name, ''),
       COALESCE(pm.bank_bin IS NOT NULL AND pm.account_no IS NOT NULL AND pm.account_name IS NOT NULL, false)
FROM payments p
JOIN meetups mt ON mt.id = p.meetup
LEFT JOIN members pm ON pm.id = mt.paid_by
WHERE p.meetup = $1 AND (p.response = $2 OR ($3::text IS NOT NULL AND p.member = $3))
ORDER BY p.position, p.id LIMIT 1`

// mine is the caller's own part: their answer, their drink lines and total and
// their share. Nobody else's row is read.
func (s *Service) mine(ctx context.Context, meetup, token, member string) (map[string]any, error) {
	me := map[string]any{"response": nil, "orders": []map[string]any{}, "order_total": int64(0), "payment": nil}
	row, found, err := responses.FindOwn(ctx, s.pool, meetup, token, member)
	if err != nil || !found {
		return me, err
	}
	me["response"] = row.Wire(true)

	var who *string
	if row.Member != nil {
		who = row.Member
	}
	rows, err := s.pool.Query(ctx, selectOrders, meetup, row.ID, who)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	lines := []map[string]any{}
	var total int64
	for rows.Next() {
		var id, m, name, item, size, sugar, ice, note string
		var mem *string
		var qty int
		var amount int64
		if err := rows.Scan(&id, &m, &mem, &name, &item, &size, &sugar, &ice, &note, &qty, &amount); err != nil {
			return nil, err
		}
		total += amount
		lines = append(lines, map[string]any{"id": id, "meetup": m, "member": mem, "name": name, "item": item,
			"size": size, "sugar": sugar, "ice": ice, "note": note, "qty": qty, "amount": amount})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	me["orders"], me["order_total"] = lines, total

	var pid, status, payer string
	var amount int64
	var hasBank bool
	err = s.pool.QueryRow(ctx, selectPayment, meetup, row.ID, who).Scan(&pid, &amount, &status, &payer, &hasBank)
	switch {
	case err == nil:
		me["payment"] = map[string]any{"id": pid, "amount": amount, "status": status, "payer_name": payer, "has_bank": hasBank}
	case !isNoRows(err):
		return nil, err
	}
	return me, nil
}
