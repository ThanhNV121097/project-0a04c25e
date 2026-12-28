package billing

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/text/unicode/norm"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/members"
)

const (
	requestTimeout = 5 * time.Second
	guestHeader    = "X-Guest-Token"
	// maxMoney keeps four bill figures summed inside what a browser holds exactly (2^53).
	maxMoney  = 1_000_000_000_000
	maxShares = 100
)

// Caller is the signed-in member a request carries; the zero Caller is nobody.
type Caller struct {
	MemberID string
	Role     string // "organizer" or "admin"
}

// Admin reports whether the caller holds the Admin role.
func (c Caller) Admin() bool { return c.Role == "admin" }

// Service is the billing routes.
type Service struct {
	pool     *pgxpool.Pool
	identify func(*http.Request) (Caller, error)
	bankOf   func(context.Context, string) (members.Bank, error)
}

// New makes the service. identify resolves the session cookie; bankOf reads a
// member's bank details (members.Service.BankOf).
func New(pool *pgxpool.Pool, identify func(*http.Request) (Caller, error), bankOf func(context.Context, string) (members.Bank, error)) *Service {
	return &Service{pool: pool, identify: identify, bankOf: bankOf}
}

// Register mounts the routes. They are /v1/...: the edge strips /api.
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/meetups/{id}/bill", s.getBill)
	mux.HandleFunc("POST /v1/meetups/{id}/split-previews", s.preview)
	mux.HandleFunc("PUT /v1/meetups/{id}/bill", s.save)
	mux.HandleFunc("PATCH /v1/payments/{id}", s.mark)
	mux.HandleFunc("GET /v1/payments/{id}/qr", s.qr)
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func (s *Service) fail(w http.ResponseWriter, r *http.Request, err error) {
	e := apikit.Classify(err)
	if e.Status >= http.StatusInternalServerError {
		slog.Error("billing request failed", "err", err, "request_id", w.Header().Get(apikit.RequestIDHeader), "path", r.URL.Path)
	}
	apikit.Write(w, r, e)
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Cache-Control", "no-store")
	apikit.JSON(w, status, v)
}

// member is the signed-in caller, or the 401 already written.
func (s *Service) member(w http.ResponseWriter, r *http.Request) (Caller, bool) {
	c, err := s.identify(r)
	if err != nil {
		s.fail(w, r, err)
		return Caller{}, false
	}
	if c.MemberID == "" {
		apikit.Write(w, r, apikit.Unauthenticated())
		return Caller{}, false
	}
	return c, true
}

// writer is member for a route that changes something: a personal link, which
// wins over the cookie, can never be the organizer, so it is refused first.
func (s *Service) writer(w http.ResponseWriter, r *http.Request) (Caller, bool) {
	if strings.TrimSpace(r.Header.Get(guestHeader)) != "" {
		apikit.Write(w, r, apikit.E(http.StatusForbidden, apikit.CodeDenied, "Only the organizer can change the bill."))
		return Caller{}, false
	}
	return s.member(w, r)
}

func instant(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.In(bizclock.Zone()).Format(time.RFC3339)
	return &s
}

type meetupRow struct {
	ID, Name, Status, Organizer, Mode string
	PaidBy                            *string
	Bill                              Bill
}

const (
	meetupSQL = `SELECT id, name, status, organizer, split_mode, paid_by, bill_total, bill_shipping, bill_discount, bill_tip FROM meetups WHERE id = $1`
	lockSQL   = meetupSQL + ` FOR UPDATE`
)

func loadMeetup(ctx context.Context, q querier, id string, lock bool) (meetupRow, error) {
	sql := meetupSQL
	if lock {
		sql = lockSQL
	}
	var m meetupRow
	err := q.QueryRow(ctx, sql, id).Scan(&m.ID, &m.Name, &m.Status, &m.Organizer, &m.Mode, &m.PaidBy, &m.Bill.Total, &m.Bill.Shipping, &m.Bill.Discount, &m.Bill.Tip)
	if errors.Is(err, pgx.ErrNoRows) {
		return m, apikit.NotFound()
	}
	return m, err
}

// payerOf is who paid the venue: the stored payer, else the organizer.
func (m meetupRow) payerOf() string {
	if m.PaidBy != nil {
		return *m.PaidBy
	}
	return m.Organizer
}

type access int

const (
	noAccess access = iota
	participant
	manager // the meetup's organizer, or an Admin
)

// accessOf is what the caller may do on the meetup: manage it, read it as a
// participant (a response, a payment, or having paid the venue), or nothing.
func accessOf(ctx context.Context, q querier, m meetupRow, c Caller) (access, error) {
	if c.Admin() || m.Organizer == c.MemberID {
		return manager, nil
	}
	if m.PaidBy != nil && *m.PaidBy == c.MemberID {
		return participant, nil
	}
	var ok bool
	err := q.QueryRow(ctx, `
SELECT EXISTS (SELECT 1 FROM responses WHERE meetup = $1 AND member = $2)
    OR EXISTS (SELECT 1 FROM payments WHERE meetup = $1 AND member = $2)`, m.ID, c.MemberID).Scan(&ok)
	if err != nil || !ok {
		return noAccess, err
	}
	return participant, nil
}

// authorize loads nothing: it turns an access into the answer a route gives.
func authorize(a access, needManager bool) *apikit.Error {
	switch {
	case a == noAccess:
		return apikit.NotFound()
	case needManager && a != manager:
		return apikit.E(http.StatusForbidden, apikit.CodeDenied, "Only the organizer can change the bill.")
	}
	return nil
}

type payRow struct {
	ID     string
	Amount int64
	Status string
	PaidAt *time.Time
}

// person is one share-holder of a split.
type person struct {
	Key, Name string
	Member    *string
	Response  *string
	Weight    int64
	Pay       *payRow
}

// personKey is the stable identity of a person: their member, else their
// response (resolved to the member that response belongs to), else their name.
func personKey(member, response, responseMember *string, name string) string {
	switch {
	case member != nil && *member != "":
		return "member:" + *member
	case responseMember != nil && *responseMember != "":
		return "member:" + *responseMember
	case response != nil && *response != "":
		return "response:" + *response
	}
	return "name:" + name
}

func sortKey(name string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(name)) {
		switch {
		case r == 'đ':
			b.WriteRune('d')
		case !unicode.Is(unicode.Mn, r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

const (
	linesSQL = `
SELECT o.member, o.response, r.member, o.name, o.amount
FROM orders o LEFT JOIN responses r ON r.id = o.response
WHERE o.meetup = $1 ORDER BY o.position, o.id`
	rowsSQL = `
SELECT p.id, p.member, p.response, r.member, p.name, p.amount, p.status, p.paid_at
FROM payments p LEFT JOIN responses r ON r.id = p.response
WHERE p.meetup = $1 ORDER BY p.position, p.id`
	rowsLockSQL = rowsSQL + ` FOR UPDATE OF p`
)

// collect is the people of a split: everyone with an order line, everyone who
// holds a payment row, and the payer. It also says whether any order line exists.
func collect(ctx context.Context, q querier, meetupID, payerID, payerName string, lock bool) ([]*person, bool, error) {
	byKey := map[string]*person{}
	var order []*person
	add := func(key, name string, member, response *string) *person {
		if p, ok := byKey[key]; ok {
			return p
		}
		p := &person{Key: key, Name: name, Response: response}
		if strings.HasPrefix(key, "member:") {
			id := strings.TrimPrefix(key, "member:")
			p.Member = &id
		} else if member != nil {
			p.Member = member
		}
		byKey[key] = p
		order = append(order, p)
		return p
	}

	sql := rowsSQL
	if lock {
		sql = rowsLockSQL
	}
	rows, err := q.Query(ctx, sql, meetupID)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var pay payRow
		var name string
		var member, response, rmember *string
		if err := rows.Scan(&pay.ID, &member, &response, &rmember, &name, &pay.Amount, &pay.Status, &pay.PaidAt); err != nil {
			return nil, false, err
		}
		p := add(personKey(member, response, rmember, name), name, member, response)
		if p.Pay == nil {
			p.Pay = &pay
		}
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	rows.Close()

	lines, err := q.Query(ctx, linesSQL, meetupID)
	if err != nil {
		return nil, false, err
	}
	defer lines.Close()
	hasOrders := false
	for lines.Next() {
		var amount int64
		var name string
		var member, response, rmember *string
		if err := lines.Scan(&member, &response, &rmember, &name, &amount); err != nil {
			return nil, false, err
		}
		hasOrders = true
		add(personKey(member, response, rmember, name), name, member, response).Weight += amount
	}
	if err := lines.Err(); err != nil {
		return nil, false, err
	}
	lines.Close()

	add("member:"+payerID, payerName, &payerID, nil)
	sort.SliceStable(order, func(i, j int) bool {
		a, b := sortKey(order[i].Name), sortKey(order[j].Name)
		if a != b {
			return a < b
		}
		return order[i].Key < order[j].Key
	})
	return order, hasOrders, nil
}

func weights(people []*person) []Weight {
	out := make([]Weight, len(people))
	for i, p := range people {
		out[i] = Weight{Key: p.Key, Amount: p.Weight}
	}
	return out
}

func memberName(ctx context.Context, q querier, id string) (string, error) {
	var name string
	err := q.QueryRow(ctx, `SELECT name FROM members WHERE id = $1`, id).Scan(&name)
	return name, err
}

func (s *Service) hasBank(ctx context.Context, memberID string) (bool, error) {
	b, err := s.bankOf(ctx, memberID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil && b.Complete(), err
}

// restage moves the meetup between split and settled from the paid count, and
// only when it is in one of the stages from.
func restage(ctx context.Context, q querier, meetupID string, from ...string) error {
	var paid, total int
	if err := q.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status = 'paid'), count(*) FROM payments WHERE meetup = $1`, meetupID).Scan(&paid, &total); err != nil {
		return err
	}
	next := "split"
	if total > 0 && paid == total {
		next = "settled"
	}
	_, err := q.Exec(ctx, `UPDATE meetups SET status = $2, updated_at = $4::timestamptz WHERE id = $1 AND status = ANY($3) AND status <> $2`, meetupID, next, from, bizclock.Now())
	return err
}
