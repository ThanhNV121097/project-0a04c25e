// Package survey serves the Organizer's reading of a meetup's answers and the
// lock of its final time and café (SURV-006, SURV-007): the aggregate
// GET /v1/meetups/{id}/survey-results and POST /v1/meetups/{id}/lock. Both are
// behind a member session; a guest token is not an identity here.
package survey

import (
	"context"
	"log/slog"
	"mime"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
)

const requestTimeout = 5 * time.Second

// ordersLockedMessage is the sentence the SRS prints for locked orders.
const ordersLockedMessage = "Orders are locked. Ask the organizer if something has to change."

// Identity is who the session says is asking; the zero value is anonymous.
type Identity struct {
	MemberID string
	Role     string // "organizer" or "admin"
}

func (i Identity) admin() bool { return i.Role == "admin" }

// Service is the survey API over one pool.
type Service struct {
	pool *pgxpool.Pool
	who  func(*http.Request) (Identity, error)
}

// New builds the service; who resolves the session cookie.
func New(pool *pgxpool.Pool, who func(*http.Request) (Identity, error)) *Service {
	return &Service{pool: pool, who: who}
}

// Register mounts the routes. They are /v1/..., the edge strips /api. Neither
// is a public write, so neither is rate limited.
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/meetups/{id}/survey-results", s.results)
	mux.HandleFunc("POST /v1/meetups/{id}/lock", s.lock)
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	e := apikit.Classify(err)
	if e.Status >= http.StatusInternalServerError {
		slog.Error("survey request failed", "path", r.URL.Path, "request_id", r.Header.Get(apikit.RequestIDHeader), "err", err)
	}
	apikit.Write(w, r, e)
}

// caller answers 401 itself when nobody is signed in. The session is read
// before anything else of the request.
func (s *Service) caller(w http.ResponseWriter, r *http.Request) (Identity, bool) {
	who, err := s.who(r)
	if err != nil {
		fail(w, r, err)
		return Identity{}, false
	}
	if who.MemberID == "" {
		apikit.Write(w, r, apikit.Unauthenticated())
		return Identity{}, false
	}
	return who, true
}

// access decides what a caller may do with a meetup: its organizer and an
// Admin may; someone who answered it may read that it exists (403); anyone
// else is told it does not exist (404).
func access(ctx context.Context, q querier, meetup, organizer string, who Identity) error {
	if who.admin() || organizer == who.MemberID {
		return nil
	}
	var answered bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM responses WHERE meetup = $1 AND member = $2)`, meetup, who.MemberID).Scan(&answered); err != nil {
		return err
	}
	if !answered {
		return apikit.NotFound()
	}
	return apikit.E(http.StatusForbidden, apikit.CodeDenied, "Only the organizer can do this.")
}

func (s *Service) results(w http.ResponseWriter, r *http.Request) {
	who, ok := s.caller(w, r)
	if !ok {
		return
	}
	if q := r.URL.Query(); len(q) > 0 {
		keys := make([]string, 0, len(q))
		for k := range q {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		apikit.Write(w, r, apikit.Invalid(apikit.Detail{Field: keys[0], Code: "UNKNOWN_FIELD", Message: "This endpoint takes no query parameters."}))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	id := r.PathValue("id")

	var res Results
	// One snapshot, so the meetup's slots and the answers agree.
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		var organizer string
		var slots []string
		var invited int
		if err := tx.QueryRow(ctx, `SELECT organizer, slots, invited FROM meetups WHERE id = $1`, id).Scan(&organizer, &slots, &invited); err != nil {
			return err
		}
		if err := access(ctx, tx, id, organizer, who); err != nil {
			return err
		}
		rows, err := answers(ctx, tx, id)
		if err != nil {
			return err
		}
		res = Aggregate(id, slots, invited, rows)
		return nil
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	apikit.JSON(w, http.StatusOK, res)
}

// answers reads every response of a meetup in the order the page lists them.
func answers(ctx context.Context, q querier, meetup string) ([]Row, error) {
	rows, err := q.Query(ctx, `
SELECT id, name, rsvp, free_slots, area, budget, favourites, allergies
FROM responses WHERE meetup = $1 ORDER BY position, id`, meetup)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Row
	for rows.Next() {
		var row Row
		if err := rows.Scan(&row.ID, &row.Name, &row.RSVP, &row.FreeSlots, &row.Area, &row.Budget, &row.Favourites, &row.Allergies); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

type lockRequest struct {
	Slot  *string `json:"slot"`
	Venue *string `json:"venue"`
}

func (s *Service) lock(w http.ResponseWriter, r *http.Request) {
	who, ok := s.caller(w, r)
	if !ok {
		return
	}
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		apikit.Write(w, r, apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "The request must be JSON."))
		return
	}
	var req lockRequest
	if e := apikit.Decode(w, r, &req); e != nil {
		apikit.Write(w, r, e)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	id := r.PathValue("id")

	var view map[string]any
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		// The row lock pairs with the invite story's FOR SHARE on a vote and with
		// the order-lock's FOR UPDATE: a vote or an order-lock that commits first
		// is kept, one after is refused, never half of each.
		var m meetupRow
		err := tx.QueryRow(ctx, `
SELECT organizer, status, slots, venue_options, orders_locked, chosen_slot, venue
FROM meetups WHERE id = $1 FOR UPDATE`, id).
			Scan(&m.organizer, &m.status, &m.slots, &m.options, &m.ordersLocked, &m.chosen, &m.venue)
		if err != nil {
			return err
		}
		if err := access(ctx, tx, id, m.organizer, who); err != nil {
			return err
		}
		slot, venue, err := s.checkValues(ctx, tx, &m, req)
		if err != nil {
			return err
		}
		// A repeat of the lock that is already in place changes nothing.
		same := m.chosen != nil && *m.chosen == slot && m.venue != nil && *m.venue == venue && m.status != "surveying"
		if !same {
			if m.ordersLocked {
				return apikit.E(http.StatusConflict, apikit.CodeConflict, ordersLockedMessage,
					apikit.Detail{Code: "ORDERS_LOCKED", Message: ordersLockedMessage})
			}
			if m.status == "split" || m.status == "settled" {
				return apikit.E(http.StatusConflict, apikit.CodeConflict, "The bill is already being split, so the time and café can no longer change.",
					apikit.Detail{Code: "STAGE_NOT_ALLOWED", Message: "The meetup is past locking."})
			}
			if _, err := tx.Exec(ctx, `
UPDATE meetups SET chosen_slot = $2, venue = $3, date = $4,
  status = CASE WHEN status = 'surveying' THEN 'locked' ELSE status END, updated_at = $5
WHERE id = $1`, id, slot, venue, dayOf(slot), bizclock.Now()); err != nil {
				return err
			}
		}
		view, err = meetupView(ctx, tx, id)
		return err
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	apikit.JSON(w, http.StatusOK, view)
}

type meetupRow struct {
	organizer, status string
	slots, options    []string
	ordersLocked      bool
	chosen, venue     *string
}

// checkValues is the 422 of the lock: both values given, the slot one of the
// proposed slots, the café one of the proposed cafés (any café when none was
// proposed). Every problem is reported, in the order slot, venue.
func (s *Service) checkValues(ctx context.Context, q querier, m *meetupRow, req lockRequest) (slot, venue string, err error) {
	var details []apikit.Detail
	if req.Slot != nil {
		slot = strings.TrimSpace(*req.Slot)
	}
	if req.Venue != nil {
		venue = strings.TrimSpace(*req.Venue)
	}
	switch {
	case slot == "":
		details = append(details, apikit.Detail{Field: "slot", Code: "REQUIRED", Message: "Choose a time."})
	case !slices.Contains(m.slots, slot):
		details = append(details, apikit.Detail{Field: "slot", Code: "NOT_IN_SET", Message: "That time was not proposed."})
	}
	switch {
	case venue == "":
		details = append(details, apikit.Detail{Field: "venue", Code: "REQUIRED", Message: "Choose a café."})
	case len(m.options) > 0:
		if !slices.Contains(m.options, venue) {
			details = append(details, apikit.Detail{Field: "venue", Code: "NOT_IN_SET", Message: "That café was not proposed."})
		}
	default:
		var exists bool
		if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM venues WHERE id = $1)`, venue).Scan(&exists); err != nil {
			return "", "", err
		}
		if !exists {
			details = append(details, apikit.Detail{Field: "venue", Code: "NOT_IN_SET", Message: "That café does not exist."})
		}
	}
	if len(details) > 0 {
		return "", "", apikit.Invalid(details...)
	}
	return slot, venue, nil
}

// dayOf is the day of a "YYYY-MM-DDTHH:mm" slot, as written.
func dayOf(slot string) string {
	if len(slot) >= len(time.DateOnly) {
		return slot[:len(time.DateOnly)]
	}
	return slot
}

// meetupView is the Meetup of the project contract (§2.7) as the lock answers it.
func meetupView(ctx context.Context, q querier, id string) (map[string]any, error) {
	var (
		created, updated                                    time.Time
		source, venue, chosen, paidBy, venueName, venueArea *string
		name, description, status, organizer, date, code    string
		split, organizerName                                string
		options, slots                                      []string
		invited, guests                                     int
		ordersLocked                                        bool
		total, shipping, discount, tip                      int64
	)
	err := q.QueryRow(ctx, `
SELECT m.created_at, m.updated_at, m.source, m.name, m.description, m.status, m.organizer, m.venue,
       m.venue_options, m.slots, m.chosen_slot, m.date, m.invite_code, m.invited, m.guests, m.orders_locked,
       m.bill_total, m.bill_shipping, m.bill_discount, m.bill_tip, m.split_mode, m.paid_by,
       o.name, v.name, v.area
FROM meetups m
JOIN members o ON o.id = m.organizer
LEFT JOIN venues v ON v.id = m.venue
WHERE m.id = $1`, id).Scan(&created, &updated, &source, &name, &description, &status, &organizer, &venue,
		&options, &slots, &chosen, &date, &code, &invited, &guests, &ordersLocked,
		&total, &shipping, &discount, &tip, &split, &paidBy,
		&organizerName, &venueName, &venueArea)
	if err != nil {
		return nil, err
	}
	var responses, going, notGoing, drinks int
	if err := q.QueryRow(ctx, `
SELECT count(*), count(*) FILTER (WHERE rsvp = 'going'), count(*) FILTER (WHERE rsvp = 'not_going')
FROM responses WHERE meetup = $1`, id).Scan(&responses, &going, &notGoing); err != nil {
		return nil, err
	}
	if err := q.QueryRow(ctx, `SELECT COALESCE(sum(qty), 0) FROM orders WHERE meetup = $1`, id).Scan(&drinks); err != nil {
		return nil, err
	}
	invitedN := max(invited, responses)
	view := map[string]any{
		"id": id, "created_at": instant(created), "updated_at": instant(updated),
		"name": name, "description": description, "status": status, "organizer": organizer,
		"venue": venue, "venue_options": nonNil(options), "slots": nonNil(slots), "chosen_slot": chosen,
		"date": date, "invite_code": code, "invited": invited, "guests": guests, "orders_locked": ordersLocked,
		"bill_total": total, "bill_shipping": shipping, "bill_discount": discount, "bill_tip": tip,
		"split_mode": split, "paid_by": paidBy,
		"organizer_name": organizerName, "venue_name": venueName, "venue_area": venueArea,
		"counts": map[string]int{
			"invited_n": invitedN, "responses": responses, "going": going, "not_going": notGoing,
			"no_answer": max(0, invitedN-going-notGoing), "waiting": invitedN - responses, "drinks_ordered": drinks,
		},
	}
	if source != nil {
		view["_source"] = *source
	}
	return view, nil
}

func instant(t time.Time) string { return t.In(bizclock.Zone()).Format(time.RFC3339) }

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
