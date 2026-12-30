// Package demo fills the site with a made-up but CONSISTENT set of records, and
// clears them again.
//
// The owner's rule: data that is invented must have a basis. An order belongs to
// somebody who answered the survey for that meetup, a meetup to an organizer who
// can sign in, a payment to somebody who ordered. So nothing here floats: every
// record points at an account that exists (the Organizer and the Admin the site
// already has, plus a few made-up members who cannot sign in) and every record
// is marked source = 'demo', which is what Clear takes out and nothing else.
//
// What it never invents: where money goes. No bank, account number or holder is
// written onto anybody; a payer without one is shown the bill without a QR, and
// the organizer who wants it enters their own.
package demo

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/billing"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
)

// Source marks every record this package writes.
const Source = "demo"

// RunName is the seed_runs row that says the demo set was loaded at boot once.
// Clear leaves it, so a cleared site is not filled again on its next restart.
const RunName = "demo-data-v1"

// ErrNoAccount is Load asked of a site with no organizer and no admin to own it.
var ErrNoAccount = errors.New("demo: there is no organizer or admin account to own the records")

// Collections is every table the demo touches, children before parents: the
// order Clear deletes in.
var Collections = []string{"payments", "orders", "responses", "meetups", "venues", "menu_items", "members", "banks"}

// Master is what Clear keeps. Venues and menus are the lists a meetup chooses
// from, banks are the transfer codes, and members are the accounts that sign in
// (the made-up ones go).
var Master = []string{"banks", "venues", "menu_items", "members"}

// Report is what a call did, by collection.
type Report struct {
	Added   map[string]int `json:"added,omitempty"`
	Removed map[string]int `json:"removed,omitempty"`
}

// Count is how many records a collection holds and how many of them are demo.
type Count struct {
	Total int `json:"total"`
	Demo  int `json:"demo"`
}

// Status is what the admin's Data panel shows before it asks to clear.
type Status struct {
	Collections map[string]Count `json:"collections"`
	// Master names what Clear keeps.
	Master []string `json:"master"`
}

// Counts reads every collection's size.
func Counts(ctx context.Context, pool *pgxpool.Pool) (Status, error) {
	out := Status{Collections: map[string]Count{}, Master: Master}
	for _, c := range Collections {
		var n Count
		// c is one of Collections, never input.
		q := `SELECT count(*)::int, count(*) FILTER (WHERE source = $1)::int FROM ` + c
		if err := pool.QueryRow(ctx, q, Source).Scan(&n.Total, &n.Demo); err != nil {
			return out, fmt.Errorf("count %s: %w", c, err)
		}
		out.Collections[c] = n
	}
	return out, nil
}

// Clear removes everything but master data, in one transaction: every meetup
// with its answers, orders and payments (the demo ones and anybody's real ones —
// the admin has been asked to confirm), the made-up members and the sessions
// of the removed. Banks, venues, menus and every real account stay.
func Clear(ctx context.Context, pool *pgxpool.Pool) (Report, error) {
	rep := Report{Removed: map[string]int{}}
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		del := func(name, stmt string, args ...any) error {
			tag, err := tx.Exec(ctx, stmt, args...)
			if err != nil {
				return fmt.Errorf("clear %s: %w", name, err)
			}
			rep.Removed[name] += int(tag.RowsAffected())
			return nil
		}
		// Children first; meetups cascade to the rest, but they are counted.
		for _, name := range []string{"payments", "orders", "responses", "meetups"} {
			if err := del(name, `DELETE FROM `+name); err != nil {
				return err
			}
		}
		// A made-up member's sessions go with them (sessions.member cascades).
		return del("members", `DELETE FROM members WHERE source = $1`, Source)
	})
	return rep, err
}

// Load writes the demo set. It is safe to run twice: every record has a fixed
// id and a second run adds nothing that is already there.
func Load(ctx context.Context, pool *pgxpool.Pool) (Report, error) {
	rep := Report{Added: map[string]int{}}
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		w := &writer{ctx: ctx, tx: tx, rep: rep}
		return w.run(bizclock.Now())
	})
	return rep, err
}

type writer struct {
	ctx context.Context
	tx  pgx.Tx
	rep Report
}

// insert runs one INSERT ... ON CONFLICT (id) DO NOTHING and counts what landed.
func (w *writer) insert(name, stmt string, args ...any) (bool, error) {
	tag, err := w.tx.Exec(w.ctx, stmt, args...)
	if err != nil {
		return false, fmt.Errorf("demo %s: %w", name, err)
	}
	if tag.RowsAffected() > 0 {
		w.rep.Added[name]++
	}
	return tag.RowsAffected() > 0, nil
}

// account is the first sign-in of a role that is not made up.
func (w *writer) account(role string) (id string, err error) {
	err = w.tx.QueryRow(w.ctx, `
SELECT id FROM members
WHERE role = $1 AND source IS DISTINCT FROM $2 AND password_hash IS NOT NULL
ORDER BY created_at, id LIMIT 1`, role, Source).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return id, err
}

func (w *writer) run(now time.Time) error {
	orgID, err := w.account("organizer")
	if err != nil {
		return err
	}
	admID, err := w.account("admin")
	if err != nil {
		return err
	}
	if orgID == "" && admID == "" {
		return ErrNoAccount
	}
	// A site with only one of the two gives that account every meetup.
	if orgID == "" {
		orgID = admID
	}
	if admID == "" {
		admID = orgID
	}

	// Venues and menus: the lists a meetup chooses from.
	for vi, v := range venues {
		if _, err := w.insert("venues", `
INSERT INTO venues (id, position, source, name, area, kind, notes, created_by)
SELECT $1::text, COALESCE(MAX(position) + 1, 0), $2::text, $3::text, $4::text, $5::text, $6::text, $7::text FROM venues
ON CONFLICT (id) DO NOTHING`, v.ID, Source, v.Name, v.Area, v.Kind, v.Notes, orgID); err != nil {
			return err
		}
		for ii, it := range v.Menu {
			if _, err := w.insert("menu_items", `
INSERT INTO menu_items (id, position, source, venue, name, kind, price_m, price_l)
SELECT $1::text, COALESCE(MAX(position) + 1, 0), $2::text, $3::text, $4::text, $5::text, $6::bigint, $7::bigint FROM menu_items
ON CONFLICT (id) DO NOTHING`, itemID(vi, ii), Source, v.ID, it.Name, it.Kind, it.M, it.L); err != nil {
				return err
			}
		}
	}

	// Made-up members: they answer surveys and order, and cannot sign in.
	for _, m := range people {
		if _, err := w.insert("members", `
INSERT INTO members (id, position, source, name, email, password_hash, role, reminder_channel)
SELECT $1::text, COALESCE(MAX(position) + 1, 0), $2::text, $3::text, $4::text, NULL, 'organizer', $5::text FROM members
ON CONFLICT DO NOTHING`, m.ID, Source, m.Name, m.Email, m.Channel); err != nil {
			return err
		}
	}

	owner := map[string]string{"org": orgID, "adm": admID}
	for i, mt := range meetupPlans {
		if err := w.meetup(i, mt, owner[mt.Owner], now); err != nil {
			return err
		}
	}
	return nil
}

// day is a date offset from today, as the site writes dates.
func day(now time.Time, off int) string { return bizclock.Day(now.AddDate(0, 0, off)) }

func itemID(venue, item int) string {
	return "demo-item-" + strconv.Itoa(venue) + "-" + strconv.Itoa(item)
}

// who is one person at a meetup: a member (who may be made up), or a guest
// known by the name they gave.
type who struct {
	member *string
	name   string
	resp   string
}

func (w *writer) meetup(i int, p meetupPlan, organizer string, now time.Time) error {
	id := "demo-meetup-" + strconv.Itoa(i+1)
	slots := make([]string, len(p.SlotOffsets))
	for k, off := range p.SlotOffsets {
		slots[k] = fmt.Sprintf("%sT%02d:%02d", day(now, off), p.Hour+k, 30*(k%2))
	}
	var chosen *string
	var venue *string
	if p.Status != "surveying" {
		chosen = &slots[0]
		v := venues[p.Venue].ID
		venue = &v
	}
	date := slots[0][:10]
	options := []string{venues[p.Venue].ID, venues[(p.Venue+1)%len(venues)].ID}
	var billTotal, ship, disc int64
	payerID := (*string)(nil)

	// Who answered: the organizer, then made-up members, then guests with only a name.
	var crew []who
	crew = append(crew, who{member: &organizer, name: "", resp: id + "-r0"})
	for k, pi := range p.People {
		m := people[pi]
		mid := m.ID
		crew = append(crew, who{member: &mid, name: m.Name, resp: id + "-r" + strconv.Itoa(k+1)})
	}
	for k, g := range p.Guests {
		crew = append(crew, who{name: g, resp: id + "-g" + strconv.Itoa(k+1)})
	}
	var orgName string
	if err := w.tx.QueryRow(w.ctx, `SELECT name FROM members WHERE id = $1`, organizer).Scan(&orgName); err != nil {
		return err
	}
	crew[0].name = orgName

	// Who is going: the organizer, then each made-up member as the plan says,
	// then the guests, who are always going.
	rsvps := make([]string, len(crew))
	for k := range crew {
		rsvps[k] = "going"
		if k > 0 && k <= len(p.People) {
			switch p.Pending[k-1] {
			case 'p':
				rsvps[k] = "pending"
			case 'n':
				rsvps[k] = "not_going"
			}
		}
	}

	// The orders first, because the bill is what they add up to. Only somebody
	// who is going orders.
	type line struct {
		who    who
		item   string
		size   string
		sugar  string
		ice    string
		qty    int
		amount int64
	}
	var lines []line
	if p.Orders {
		v := venues[p.Venue]
		for k, c := range crew {
			if rsvps[k] != "going" || len(lines) >= p.Orderers {
				continue
			}
			ix := (k*2 + i) % len(v.Menu)
			it := v.Menu[ix]
			size, price := "M", it.M
			if k%3 == 1 && it.L != nil {
				size, price = "L", *it.L
			}
			qty := 1
			if k == 2 {
				qty = 2
			}
			lines = append(lines, line{c, itemID(p.Venue, ix), size, []string{"50", "30", "70", "0", "100"}[k%5],
				[]string{"regular", "less", "none"}[k%3], qty, price * int64(qty)})
			billTotal += price * int64(qty)
		}
	}
	if p.Bill {
		ship, disc = 15000, 20000
		payerID = &organizer
	}

	created := now.AddDate(0, 0, p.CreatedDaysAgo*-1)
	inserted, err := w.insert("meetups", `
INSERT INTO meetups (id, position, source, created_at, updated_at, name, description, status, organizer, venue, venue_options,
                     slots, chosen_slot, date, invite_code, invited, guests, orders_locked, bill_total, bill_shipping,
                     bill_discount, bill_tip, split_mode, paid_by)
SELECT $1::text, COALESCE(MAX(position) + 1, 0), $2::text, $3::timestamptz, $3::timestamptz, $4::text, $5::text, $6::text, $7::text,
       $8::text, $9::text[], $10::text[], $11::text, $12::text, $13::text, $14::int, $15::int, $16::boolean, $17::bigint,
       $18::bigint, $19::bigint, 0, $20::text, $21::text FROM meetups
ON CONFLICT (id) DO NOTHING`,
		id, Source, created, p.Name, p.Description, p.Status, organizer, venue, options, slots, chosen, date,
		"demo-"+strconv.Itoa(i+1), len(crew)+p.ExtraInvited, len(p.Guests), p.Locked, billTotal, ship, disc, p.Split, payerID)
	if err != nil {
		return err
	}
	if !inserted {
		return nil // loaded before: its answers, orders and payments are there too
	}

	for k, c := range crew {
		rsvp := rsvps[k]
		free := []string{} // never nil: the column is NOT NULL and nil is NULL
		if rsvp == "going" {
			free = slots[:max(1, len(slots)-k%len(slots))]
		}
		area := []string{"Quận 1", "Quận 3", "Bình Thạnh", "Phú Nhuận"}[k%4]
		budget := int64(35000 + 5000*(k%4))
		if _, err := w.insert("responses", `
INSERT INTO responses (id, position, source, meetup, member, name, rsvp, free_slots, area, budget, favourites, allergies)
SELECT $1::text, COALESCE(MAX(position) + 1, 0), $2::text, $3::text, $4::text, $5::text, $6::text, $7::text[], $8::text,
       $9::bigint, $10::text, $11::text FROM responses
ON CONFLICT (id) DO NOTHING`, c.resp, Source, id, c.member, c.name, rsvp, free, area, budget,
			[]string{"Cà phê sữa", "Trà đào", "Bạc xỉu", "Trà sen vàng"}[k%4], []string{"", "", "Hạt", ""}[k%4]); err != nil {
			return err
		}
	}
	for k, l := range lines {
		member := l.who.member
		if _, err := w.insert("orders", `
INSERT INTO orders (id, position, source, meetup, member, response, name, item, size, sugar, ice, note, qty, amount)
SELECT $1::text, COALESCE(MAX(position) + 1, 0), $2::text, $3::text, $4::text, $5::text, $6::text, $7::text, $8::text,
       $9::text, $10::text, '', $11::int, $12::bigint FROM orders
ON CONFLICT (id) DO NOTHING`, id+"-o"+strconv.Itoa(k+1), Source, id, member, l.who.resp, l.who.name, l.item, l.size, l.sugar, l.ice, l.qty, l.amount); err != nil {
			return err
		}
	}
	if !p.Bill {
		return nil
	}

	// Payments: the one split the app itself makes (billing.Split), so the shares
	// add up to the bill exactly. The payer is the organizer and has paid.
	weights := make([]billing.Weight, 0, len(lines))
	byKey := map[string]who{}
	for _, l := range lines {
		key := "response:" + l.who.resp
		if l.who.member != nil {
			key = "member:" + *l.who.member
		}
		weights = append(weights, billing.Weight{Key: key, Amount: l.amount})
		byKey[key] = l.who
	}
	shares, err := billing.Split(billing.Bill{Total: billTotal, Shipping: ship, Discount: disc}, p.Split, "member:"+organizer, weights, nil)
	if err != nil {
		return fmt.Errorf("demo split of %s: %w", id, err)
	}
	for k, wt := range weights {
		person := byKey[wt.Key]
		paid := wt.Key == "member:"+organizer || p.Status == "settled" || (p.Status == "split" && k == 1)
		var paidAt *time.Time
		status := "unpaid"
		if paid {
			status = "paid"
			t := now.AddDate(0, 0, -p.PaidDaysAgo)
			paidAt = &t
		}
		var member, response *string
		if person.member != nil {
			member = person.member
		} else {
			r := person.resp
			response = &r
		}
		if _, err := w.insert("payments", `
INSERT INTO payments (id, position, source, meetup, member, response, name, amount, status, paid_at)
SELECT $1::text, COALESCE(MAX(position) + 1, 0), $2::text, $3::text, $4::text, $5::text, $6::text, $7::bigint, $8::text, $9::timestamptz FROM payments
ON CONFLICT (id) DO NOTHING`, id+"-p"+strconv.Itoa(k+1), Source, id, member, response, person.name, shares[wt.Key], status, paidAt); err != nil {
			return err
		}
	}
	return nil
}

// Seed loads the demo set once at boot: the first start after it ships, and no
// other (Clear leaves the run recorded). A site with no account to own it waits
// for the next start, and no error stops the boot.
func Seed(ctx context.Context, pool *pgxpool.Pool) error {
	var done bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM seed_runs WHERE name = $1)`, RunName).Scan(&done); err != nil {
		return err
	}
	if done {
		return nil
	}
	if _, err := Load(ctx, pool); err != nil {
		if errors.Is(err, ErrNoAccount) {
			return nil
		}
		return err
	}
	_, err := pool.Exec(ctx, `INSERT INTO seed_runs (name) VALUES ($1) ON CONFLICT DO NOTHING`, RunName)
	return err
}
