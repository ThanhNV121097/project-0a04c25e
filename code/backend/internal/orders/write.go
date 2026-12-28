package orders

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/ratelimit"
)

const (
	maxNote       = 120
	maxLines      = 50 // per person per meetup: Members are not rate limited, so this bounds every list
	defaultSize   = "M"
	defaultSugar  = "50"
	defaultIce    = "regular"
	maxQty        = 9
	maxMenuPrice  = 9_999_999
	maxMenuName   = 80
	defaultKind   = "other"
	memberKeyHead = "member:"
)

var (
	sizes  = []string{"M", "L"}
	sugars = []string{"0", "30", "50", "70", "100"}
	ices   = []string{"none", "less", "regular"}
	kinds  = []string{"coffee", "tea", "milk_tea", "other"}
)

func oneOf(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// Order is a drink line as the browser sees it. The internal response column is never sent.
type Order struct {
	ID        string  `json:"id"`
	Meetup    string  `json:"meetup"`
	Member    *string `json:"member"`
	Name      string  `json:"name"`
	Item      string  `json:"item"`
	Size      string  `json:"size"`
	Sugar     string  `json:"sugar"`
	Ice       string  `json:"ice"`
	Note      string  `json:"note"`
	Qty       int     `json:"qty"`
	Amount    int64   `json:"amount"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

func readOrder(ctx context.Context, q querier, id string) (Order, error) {
	var o Order
	var created, updated time.Time
	err := q.QueryRow(ctx, `
SELECT id, meetup, member, name, item, size, sugar, ice, note, qty, amount, created_at, updated_at
FROM orders WHERE id = $1`, id).
		Scan(&o.ID, &o.Meetup, &o.Member, &o.Name, &o.Item, &o.Size, &o.Sugar, &o.Ice, &o.Note, &o.Qty, &o.Amount, &created, &updated)
	o.CreatedAt, o.UpdatedAt = wire(created), wire(updated)
	return o, err
}

// meetupRow is the part of a meetup the order rules read.
type meetupRow struct {
	ID        string
	Organizer string
	Status    string
	Venue     *string
	Locked    bool
}

// Order writes take FOR NO KEY UPDATE and the lock takes FOR UPDATE: the two
// exclude each other, so an order that commits before the lock stands and one
// that starts after it sees the flag. FOR SHARE would deadlock two people
// placing the first line of a Locked meetup at once (both then update its stage).
const (
	meetupForOrder = `SELECT id, organizer, status, venue, orders_locked FROM meetups WHERE id = $1 FOR NO KEY UPDATE`
	meetupForLock  = `SELECT id, organizer, status, venue, orders_locked FROM meetups WHERE id = $1 FOR UPDATE`
)

func loadMeetup(ctx context.Context, q querier, stmt, id string) (meetupRow, error) {
	var m meetupRow
	err := q.QueryRow(ctx, stmt, id).Scan(&m.ID, &m.Organizer, &m.Status, &m.Venue, &m.Locked)
	return m, err
}

// standing is where the actor stands in one meetup.
type standing struct {
	participant bool
	going       bool
	name        string
}

// standing reads the actor's answer in the meetup. The organizer with no answer
// counts as Going: creating a meetup writes no answer, and the organizer's own
// cup has to be in the bill.
func (a actor) standing(ctx context.Context, q querier, m meetupRow) (standing, error) {
	if a.guest != nil {
		if a.guest.Meetup != m.ID {
			return standing{}, nil
		}
		var rsvp string
		err := q.QueryRow(ctx, `SELECT name, rsvp FROM responses WHERE id = $1`, a.guest.ResponseID).Scan(&a.guest.Name, &rsvp)
		return standing{participant: true, going: rsvp == "going", name: a.guest.Name}, err
	}
	var st standing
	var rsvp string
	err := q.QueryRow(ctx, `SELECT name, rsvp FROM responses WHERE meetup = $1 AND member = $2`, m.ID, a.caller.MemberID).Scan(&st.name, &rsvp)
	switch {
	case err == nil:
		st.participant, st.going = true, rsvp == "going"
	case errors.Is(err, pgx.ErrNoRows) && m.Organizer == a.caller.MemberID:
		st.participant, st.going = true, true
		err = q.QueryRow(ctx, `SELECT name FROM members WHERE id = $1`, a.caller.MemberID).Scan(&st.name)
	}
	return st, err
}

// values is one line's choices after defaults.
type values struct {
	item, size, sugar, ice, note string
	qty                          int
}

func (v values) check() []apikit.Detail {
	var d []apikit.Detail
	if v.item == "" {
		d = append(d, detail("item", "REQUIRED", "Choose a drink."))
	}
	if !oneOf(sizes, v.size) {
		d = append(d, detail("size", "NOT_ALLOWED_VALUE", "Choose M or L."))
	}
	if !oneOf(sugars, v.sugar) {
		d = append(d, detail("sugar", "NOT_ALLOWED_VALUE", "Choose 0, 30, 50, 70 or 100."))
	}
	if !oneOf(ices, v.ice) {
		d = append(d, detail("ice", "NOT_ALLOWED_VALUE", "Choose none, less or regular."))
	}
	if utf8.RuneCountInString(v.note) > maxNote {
		d = append(d, detail("note", "TOO_LONG", "At most 120 characters."))
	}
	if v.qty < 1 || v.qty > maxQty {
		d = append(d, detail("qty", "OUT_OF_RANGE", "From 1 to 9."))
	}
	return d
}

// lineIn is the body of a change; a create adds the meetup and the discarded amount.
type lineIn struct {
	Item  *string `json:"item"`
	Size  *string `json:"size"`
	Sugar *string `json:"sugar"`
	Ice   *string `json:"ice"`
	Note  *string `json:"note"`
	Qty   *int    `json:"qty"`
}

type createIn struct {
	Meetup *string `json:"meetup"`
	lineIn
	// Amount is defined and discarded: the price is the menu's, never the browser's.
	Amount json.RawMessage `json:"amount"`
}

// UnmarshalJSON lets the embedded body's fields sit beside meetup and amount
// while apikit.Decode still refuses any other key.
func (c *createIn) UnmarshalJSON(b []byte) error {
	var flat struct {
		Meetup *string         `json:"meetup"`
		Item   *string         `json:"item"`
		Size   *string         `json:"size"`
		Sugar  *string         `json:"sugar"`
		Ice    *string         `json:"ice"`
		Note   *string         `json:"note"`
		Qty    *int            `json:"qty"`
		Amount json.RawMessage `json:"amount"`
	}
	if err := decodeStrict(b, &flat); err != nil {
		return err
	}
	c.Meetup, c.Amount = flat.Meetup, flat.Amount
	c.lineIn = lineIn{Item: flat.Item, Size: flat.Size, Sugar: flat.Sugar, Ice: flat.Ice, Note: flat.Note, Qty: flat.Qty}
	return nil
}

func decodeStrict(b []byte, v any) error {
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func str(p *string, dflt string) string {
	if p == nil {
		return dflt
	}
	return strings.TrimSpace(*p)
}

// priced is a menu row read inside the order's transaction.
type priced struct {
	venue  string
	priceM int64
	priceL *int64
}

func loadItem(ctx context.Context, q querier, id string) (priced, error) {
	var p priced
	err := q.QueryRow(ctx, `SELECT venue, price_m, price_l FROM menu_items WHERE id = $1`, id).Scan(&p.venue, &p.priceM, &p.priceL)
	return p, err
}

// amount is the price of the chosen size times the quantity; L needs a price of its own.
func (p priced) amount(size string, qty int) (int64, *apikit.Error) {
	if size == "L" {
		if p.priceL == nil {
			return 0, invalid(detail("size", "NOT_ALLOWED_VALUE", "This drink is not offered in size L."))
		}
		return *p.priceL * int64(qty), nil
	}
	return p.priceM * int64(qty), nil
}

// countOf is how many lines the actor has in the meetup.
func countOf(ctx context.Context, q querier, meetup string, a actor) (int, error) {
	var n int
	var err error
	if a.guest != nil {
		err = q.QueryRow(ctx, `SELECT count(*) FROM orders WHERE response = $1`, a.guest.ResponseID).Scan(&n)
	} else {
		err = q.QueryRow(ctx, `SELECT count(*) FROM orders WHERE meetup = $1 AND member = $2`, meetup, a.caller.MemberID).Scan(&n)
	}
	return n, err
}

func (s *Service) create(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	a, err := s.who(ctx, r)
	if err != nil {
		failed(w, r, err)
		return
	}
	if a.admin() {
		s.generic.Fallback("create", "orders", w, r)
		return
	}
	if !a.authenticate(w, r, true) {
		return
	}
	// The session is asked first, then the limit: only a guest is counted.
	if a.guest != nil {
		if ok, wait := s.creates.Allow(ratelimit.ClientIP(r)); !ok {
			ratelimit.Refuse(w, wait)
			return
		}
	}
	var in createIn
	if e := jsonBody(w, r, &in); e != nil {
		apikit.Write(w, r, e)
		return
	}
	meetup := str(in.Meetup, "")
	if meetup == "" {
		apikit.Write(w, r, invalid(detail("meetup", "REQUIRED", "Required.")))
		return
	}
	v := values{
		item: str(in.Item, ""), size: str(in.Size, defaultSize), sugar: str(in.Sugar, defaultSugar),
		ice: str(in.Ice, defaultIce), note: str(in.Note, ""), qty: 1,
	}
	if in.Qty != nil {
		v.qty = *in.Qty
	}
	var id string
	err = retry(func() error {
		return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			m, err := loadMeetup(ctx, tx, meetupForOrder, meetup)
			if err != nil {
				return err
			}
			st, err := a.standing(ctx, tx, m)
			if err != nil {
				return err
			}
			switch {
			case !st.participant && a.guest != nil:
				return errDenied("This personal link is for another meetup.")
			case !st.participant:
				return apikit.NotFound()
			case !st.going:
				return errNotGoing()
			}
			if d := v.check(); len(d) > 0 {
				return invalid(d...)
			}
			if m.Venue == nil {
				return errNoVenue()
			}
			item, err := loadItem(ctx, tx, v.item)
			if err != nil {
				return err
			}
			if item.venue != *m.Venue {
				return invalid(detail("item", "REF_NOT_FOUND", "This drink is not on the café's menu."))
			}
			amount, e := item.amount(v.size, v.qty)
			if e != nil {
				return e
			}
			if m.Locked {
				return errLocked()
			}
			n, err := countOf(ctx, tx, meetup, a)
			if err != nil {
				return err
			}
			if n >= maxLines {
				return invalid(detail("meetup", "TOO_MANY", "At most 50 drinks per person."))
			}
			var member, response any
			if a.guest != nil {
				response = a.guest.ResponseID
			} else {
				member = a.caller.MemberID
			}
			if err := tx.QueryRow(ctx, `
INSERT INTO orders (position, meetup, member, response, name, item, size, sugar, ice, note, qty, amount)
VALUES ((SELECT COALESCE(max(position), -1) + 1 FROM orders), $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING id`, meetup, member, response, st.name, v.item, v.size, v.sugar, v.ice, v.note, v.qty, amount).Scan(&id); err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `UPDATE meetups SET status = 'ordering', updated_at = now() WHERE id = $1 AND status = 'locked'`, meetup)
			return err
		})
	})
	if err != nil {
		failed(w, r, err)
		return
	}
	o, err := readOrder(ctx, s.pool, id)
	if err != nil {
		failed(w, r, err)
		return
	}
	w.Header().Set("Location", "/v1/orders/"+id)
	apikit.JSON(w, http.StatusCreated, o)
}

// line is a stored order as the write rules read it.
type line struct {
	ID       string
	Meetup   string
	Member   *string
	Response *string
	values
}

func loadLine(ctx context.Context, q querier, id string) (line, error) {
	var l line
	err := q.QueryRow(ctx, `
SELECT id, meetup, member, response, item, size, sugar, ice, note, qty FROM orders WHERE id = $1 FOR UPDATE`, id).
		Scan(&l.ID, &l.Meetup, &l.Member, &l.Response, &l.item, &l.size, &l.sugar, &l.ice, &l.note, &l.qty)
	return l, err
}

func (l line) ownedBy(a actor) bool {
	switch {
	case a.guest != nil:
		return l.Response != nil && *l.Response == a.guest.ResponseID
	case a.caller.MemberID != "":
		return l.Member != nil && *l.Member == a.caller.MemberID
	}
	return false
}

// open locks the line's meetup, then the line, and refuses what is not the
// actor's: 403 for a line they can see but do not own, 404 for one in a meetup
// they take no part in.
func (a actor) open(ctx context.Context, tx pgx.Tx, id string) (line, meetupRow, standing, error) {
	var meetup string
	if err := tx.QueryRow(ctx, `SELECT meetup FROM orders WHERE id = $1`, id).Scan(&meetup); err != nil {
		return line{}, meetupRow{}, standing{}, err
	}
	m, err := loadMeetup(ctx, tx, meetupForOrder, meetup)
	if err != nil {
		return line{}, m, standing{}, err
	}
	l, err := loadLine(ctx, tx, id)
	if err != nil {
		return l, m, standing{}, err
	}
	st, err := a.standing(ctx, tx, m)
	if err != nil {
		return l, m, st, err
	}
	switch {
	case l.ownedBy(a):
		return l, m, st, nil
	case a.guest != nil || st.participant:
		return l, m, st, errDenied("You can only change your own drinks.")
	}
	return l, m, st, apikit.NotFound()
}

type updateIn struct {
	lineIn
}

func (s *Service) update(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	a, err := s.who(ctx, r)
	if err != nil {
		failed(w, r, err)
		return
	}
	if a.admin() {
		s.generic.Fallback("update", "orders", w, r)
		return
	}
	if !a.authenticate(w, r, true) {
		return
	}
	var in lineIn
	if e := jsonBody(w, r, &in); e != nil {
		apikit.Write(w, r, e)
		return
	}
	id := r.PathValue("id")
	err = retry(func() error {
		return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			l, m, st, err := a.open(ctx, tx, id)
			if err != nil {
				return err
			}
			if !st.going {
				return errNotGoing()
			}
			v := l.values
			if in.Item != nil {
				v.item = str(in.Item, "")
			}
			if in.Size != nil {
				v.size = str(in.Size, "")
			}
			if in.Sugar != nil {
				v.sugar = str(in.Sugar, "")
			}
			if in.Ice != nil {
				v.ice = str(in.Ice, "")
			}
			if in.Note != nil {
				v.note = str(in.Note, "")
			}
			if in.Qty != nil {
				v.qty = *in.Qty
			}
			if d := v.check(); len(d) > 0 {
				return invalid(d...)
			}
			item, err := loadItem(ctx, tx, v.item)
			if err != nil {
				return err
			}
			if in.Item != nil && (m.Venue == nil || item.venue != *m.Venue) {
				return invalid(detail("item", "REF_NOT_FOUND", "This drink is not on the café's menu."))
			}
			amount, e := item.amount(v.size, v.qty)
			if e != nil {
				return e
			}
			if m.Locked {
				return errLocked()
			}
			_, err = tx.Exec(ctx, `
UPDATE orders SET item = $2, size = $3, sugar = $4, ice = $5, note = $6, qty = $7, amount = $8, updated_at = now()
WHERE id = $1`, id, v.item, v.size, v.sugar, v.ice, v.note, v.qty, amount)
			return err
		})
	})
	if err != nil {
		failed(w, r, err)
		return
	}
	o, err := readOrder(ctx, s.pool, id)
	if err != nil {
		failed(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, o)
}

func (s *Service) remove(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	a, err := s.who(ctx, r)
	if err != nil {
		failed(w, r, err)
		return
	}
	if a.admin() {
		s.generic.Fallback("remove", "orders", w, r)
		return
	}
	if !a.authenticate(w, r, true) {
		return
	}
	id := r.PathValue("id")
	// A person who flipped to Not going can still clear their lines, so no Going check here.
	err = retry(func() error {
		return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			_, m, _, err := a.open(ctx, tx, id)
			if err != nil {
				return err
			}
			if m.Locked {
				return errLocked()
			}
			_, err = tx.Exec(ctx, `DELETE FROM orders WHERE id = $1`, id)
			return err
		})
	})
	if err != nil {
		failed(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
