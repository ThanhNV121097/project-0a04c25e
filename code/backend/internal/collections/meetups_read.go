package collections

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
)

// stageOrder is a meetup's journey; sort=status follows it, not the alphabet.
var stageOrder = []string{"surveying", "locked", "ordering", "split", "settled"}

const statusRank = `array_position(ARRAY['surveying','locked','ordering','split','settled']::text[], "status")`

// invitedN is N = max(invited, responses), worked out per row and never stored.
const invitedN = `GREATEST("invited", (SELECT count(*) FROM "responses" WHERE "responses"."meetup" = "meetups"."id"))`

// Routes are the generic writes of one collection, for a package that owns the
// Organizer's side of it and leaves the Admin's to the registry.
type Routes struct {
	Create, Update, Remove http.HandlerFunc
}

// For returns the generic writes of the named collection.
func (h *Handler) For(name string) Routes {
	as := func(f http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			r.SetPathValue("collection", name)
			f(w, r)
		}
	}
	return Routes{Create: as(h.create), Update: as(h.update), Remove: as(h.remove)}
}

// Read is one record as GET /v1/<name>/<id> answers it for caller; pgx.ErrNoRows
// when there is none or the caller may not see it.
func (h *Handler) Read(ctx context.Context, name, id string, caller Caller) (map[string]any, error) {
	c := Lookup(name)
	if c == nil {
		return nil, apikit.NotFound()
	}
	return h.read(ctx, c, id, caller)
}

func (h *Handler) read(ctx context.Context, c *Collection, id string, caller Caller) (map[string]any, error) {
	if c.Name == "meetups" {
		return readMeetup(ctx, h.Pool, id, caller)
	}
	return fetch(ctx, h.Pool, c, id, caller, false)
}

// meetupPlan is buildPlan for the meetups list: a member sees the meetups they
// organise or answered, an Admin asking scope=all sees every one, and the sorts
// invited_n and status are the journey's, worked out in SQL.
func meetupPlan(q url.Values, caller Caller) (*plan, *apikit.Error) {
	if !caller.signedIn() {
		return nil, apikit.Unauthenticated()
	}
	for _, s := range nonEmpty(q["status"]) {
		if !contains(stageOrder, s) {
			return nil, fieldProblem("status", "NOT_ALLOWED_VALUE", "Must be one of: "+strings.Join(stageOrder, ", ")+".")
		}
	}
	own := url.Values{}
	for k, v := range q {
		own[k] = v
	}
	sortKey := ""
	if vals := nonEmpty(q["sort"]); len(vals) > 0 {
		switch strings.TrimPrefix(vals[0], "-") {
		case "invited_n", "status":
			sortKey = vals[0]
			own.Del("sort")
		}
	}
	p, e := buildPlan(Lookup("meetups"), own, caller.admin())
	if e != nil {
		return nil, e
	}
	switch {
	case sortKey != "":
		p.order = meetupOrder(sortKey)
	case len(nonEmpty(q["sort"])) == 0:
		p.order = `"date" DESC, "id"`
	}
	if q.Get("scope") != "all" {
		p.args = append(p.args, caller.MemberID)
		n := "$" + itoa(len(p.args))
		cond := sqlOf(`("organizer" = `, n, ` OR "id" IN (SELECT "meetup" FROM "responses" WHERE "member" = `, n, `))`)
		if p.where == "" {
			p.where = " WHERE " + cond
		} else {
			p.where += " AND " + cond
		}
	}
	return p, nil
}

func meetupOrder(key string) string {
	dir := " ASC"
	if strings.HasPrefix(key, "-") {
		dir = " DESC"
	}
	if strings.TrimPrefix(key, "-") == "status" {
		return statusRank + dir + `, "id"`
	}
	return invitedN + dir + `, "id"`
}

// readMeetup is one meetup with its computed fields. The id of a meetup the
// caller neither organises nor answered is a pgx.ErrNoRows, like an unknown id.
func readMeetup(ctx context.Context, q querier, id string, caller Caller) (map[string]any, error) {
	if !caller.signedIn() {
		return nil, apikit.Unauthenticated()
	}
	if !caller.admin() {
		var visible bool
		err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM meetups m WHERE m.id = $1 AND (m.organizer = $2
			OR EXISTS (SELECT 1 FROM responses r WHERE r.meetup = m.id AND r.member = $2)))`, id, caller.MemberID).Scan(&visible)
		if err != nil {
			return nil, err
		}
		if !visible {
			return nil, pgx.ErrNoRows
		}
	}
	rec, err := fetch(ctx, q, Lookup("meetups"), id, caller, false)
	if err != nil {
		return nil, err
	}
	return rec, addMeetupFields(ctx, q, []map[string]any{rec})
}

type tally struct{ responses, going, notGoing, drinks int64 }

// addMeetupFields adds organizer_name, venue_name, venue_area and counts to a page
// of meetups with four queries, never one per row. counts covers all of a
// meetup's responses, whatever the caller may read of them.
func addMeetupFields(ctx context.Context, q querier, recs []map[string]any) error {
	if len(recs) == 0 {
		return nil
	}
	ids := make([]string, 0, len(recs))
	orgs, venues := []string{}, []string{}
	for _, r := range recs {
		id, _ := r["id"].(string)
		ids = append(ids, id)
		if o, _ := r["organizer"].(string); o != "" {
			orgs = append(orgs, o)
		}
		if v, _ := r["venue"].(string); v != "" {
			venues = append(venues, v)
		}
	}
	tallies := map[string]*tally{}
	at := func(id string) *tally {
		if tallies[id] == nil {
			tallies[id] = &tally{}
		}
		return tallies[id]
	}
	if err := each(ctx, q, `SELECT meetup, count(*), count(*) FILTER (WHERE rsvp = 'going'), count(*) FILTER (WHERE rsvp = 'not_going')
		FROM responses WHERE meetup = ANY($1) GROUP BY meetup`, ids, func(rows pgx.Rows) error {
		var id string
		var t tally
		if err := rows.Scan(&id, &t.responses, &t.going, &t.notGoing); err != nil {
			return err
		}
		x := at(id)
		x.responses, x.going, x.notGoing = t.responses, t.going, t.notGoing
		return nil
	}); err != nil {
		return err
	}
	if err := each(ctx, q, `SELECT meetup, COALESCE(sum(qty), 0) FROM orders WHERE meetup = ANY($1) GROUP BY meetup`, ids, func(rows pgx.Rows) error {
		var id string
		var n int64
		if err := rows.Scan(&id, &n); err != nil {
			return err
		}
		at(id).drinks = n
		return nil
	}); err != nil {
		return err
	}
	names := map[string]string{}
	if err := each(ctx, q, `SELECT id, name FROM members WHERE id = ANY($1)`, orgs, func(rows pgx.Rows) error {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return err
		}
		names[id] = name
		return nil
	}); err != nil {
		return err
	}
	type place struct{ name, area string }
	places := map[string]place{}
	if err := each(ctx, q, `SELECT id, name, area FROM venues WHERE id = ANY($1)`, venues, func(rows pgx.Rows) error {
		var id string
		var p place
		if err := rows.Scan(&id, &p.name, &p.area); err != nil {
			return err
		}
		places[id] = p
		return nil
	}); err != nil {
		return err
	}
	for _, r := range recs {
		id, _ := r["id"].(string)
		t := at(id)
		n := max(asInt(r["invited"]), t.responses)
		r["counts"] = map[string]any{
			"invited_n": n, "responses": t.responses, "going": t.going, "not_going": t.notGoing,
			"no_answer": max(0, n-t.going-t.notGoing), "waiting": n - t.responses, "drinks_ordered": t.drinks,
		}
		org, _ := r["organizer"].(string)
		r["organizer_name"] = names[org]
		venue, _ := r["venue"].(string)
		if p, ok := places[venue]; ok {
			r["venue_name"], r["venue_area"] = p.name, p.area
		} else {
			r["venue_name"], r["venue_area"] = nil, nil
		}
	}
	return nil
}

// each runs a query with one array parameter and hands every row to read.
func each(ctx context.Context, q querier, stmt string, arg []string, read func(pgx.Rows) error) error {
	if len(arg) == 0 {
		return nil
	}
	rows, err := q.Query(ctx, stmt, arg)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := read(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// stages answers GET /v1/meetup-stages: how many of the caller's meetups are at
// each stage, whatever the list is filtered to.
func (h *Handler) stages(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	caller, err := h.Sessions.Caller(r)
	if err != nil {
		failed(w, r, err)
		return
	}
	if !caller.signedIn() {
		apikit.Write(w, r, apikit.Unauthenticated())
		return
	}
	counts := make(map[string]int64, len(stageOrder))
	for _, s := range stageOrder {
		counts[s] = 0
	}
	var total int64
	rows, err := h.Pool.Query(ctx, `SELECT status, count(*) FROM meetups
		WHERE organizer = $1 OR id IN (SELECT meetup FROM responses WHERE member = $1) GROUP BY status`, caller.MemberID)
	if err != nil {
		failed(w, r, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var stage string
		var n int64
		if err := rows.Scan(&stage, &n); err != nil {
			failed(w, r, err)
			return
		}
		counts[stage] = n
		total += n
	}
	if err := rows.Err(); err != nil {
		failed(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, map[string]any{"total": total, "counts": counts})
}
