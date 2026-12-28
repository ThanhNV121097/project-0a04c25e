package habits

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/migrations"
)

// testPool applies the real tables migration to a schema of the test's own, so
// packages that test at once do not share state.
func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatal(err)
	}
	schema := "habits_" + hex.EncodeToString(b[:])
	schemaDDL := func(verb string) string {
		var ddl string
		if err := admin.QueryRow(ctx, `SELECT format($1::text, $2::text)`, verb, schema).Scan(&ddl); err != nil {
			t.Fatal(err)
		}
		return ddl
	}
	if _, err := admin.Exec(ctx, schemaDDL("CREATE SCHEMA %I")); err != nil {
		t.Fatal(err)
	}
	drop := schemaDDL("DROP SCHEMA IF EXISTS %I CASCADE")
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, _ = admin.Exec(ctx, drop)
		admin.Close()
	})
	up, err := fs.ReadFile(migrations.Files, "20261228000200_create_site_tables.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(up)); err != nil {
		t.Fatal(err)
	}
	return pool
}

func exec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
}

// server serves the routes; the caller is named by the X-Test-Member header.
func server(pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()
	New(pool, func(r *http.Request) (string, error) { return r.Header.Get("X-Test-Member"), nil }).Register(mux)
	return apikit.RequestID(apikit.PathGuard(mux))
}

func get(h http.Handler, target, member string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	if member != "" {
		req.Header.Set("X-Test-Member", member)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func statsOf(t *testing.T, h http.Handler, member string) Stats {
	t.Helper()
	rec := get(h, "/v1/habits/stats", member)
	if rec.Code != http.StatusOK {
		t.Fatalf("stats: %d %s", rec.Code, rec.Body)
	}
	var s Stats
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
		t.Fatalf("%v: %s", err, rec.Body)
	}
	return s
}

func historyOf(t *testing.T, h http.Handler, query, member string) HistoryPage {
	t.Helper()
	rec := get(h, "/v1/habits/history"+query, member)
	if rec.Code != http.StatusOK {
		t.Fatalf("history %s: %d %s", query, rec.Code, rec.Body)
	}
	var page HistoryPage
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("%v: %s", err, rec.Body)
	}
	return page
}

func ids(page HistoryPage) []string {
	out := []string{}
	for _, r := range page.Items {
		out = append(out, r.ID)
	}
	return out
}

type problem struct {
	Error struct {
		Code    string `json:"code"`
		Details []struct {
			Field string `json:"field"`
			Code  string `json:"code"`
		} `json:"details"`
	} `json:"error"`
}

func problemOf(t *testing.T, rec *httptest.ResponseRecorder) problem {
	t.Helper()
	var p problem
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("%v: %s", err, rec.Body)
	}
	return p
}

// seedGroup makes Member A (11 meetups), Member B (3 meetups A never joined)
// and Member C (nothing), with the orders, free slots and payments the cases need.
func seedGroup(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	for i, m := range []string{"m-a", "m-b", "m-c", "m-p", "m-q", "m-d"} {
		exec(t, pool, `INSERT INTO members (id, position, name, email, joined) VALUES ($1, $2, $3, $4, '2026-01-01')`,
			m, i, strings.ToUpper(m[2:]), m+"@example.com")
	}
	exec(t, pool, `UPDATE members SET name = 'Person P' WHERE id = 'm-p'`)
	exec(t, pool, `INSERT INTO venues (id, position, name) VALUES ('v-muoi', 0, 'Cà phê Muối'), ('v-hem', 1, 'Trà Sữa Hẻm')`)
	exec(t, pool, `INSERT INTO menu_items (id, position, venue, name, price_m) VALUES ('mi-1', 0, 'v-muoi', 'Bạc xỉu', 40000), ('mi-2', 1, 'v-muoi', 'Trà đào', 45000)`)

	// A's eleven meetups: 7 at Cà phê Muối then 4 at Trà Sữa Hẻm, one a day.
	for i := 1; i <= 11; i++ {
		venue, status := "v-muoi", "surveying"
		if i > 7 {
			venue = "v-hem"
		}
		switch {
		case i <= 3:
			status = "settled"
		case i == 4:
			status = "split"
		}
		var slot any
		switch i {
		case 1, 2:
			slot = fmt.Sprintf("2026-12-%02dT15:00", i)
		case 3:
			slot = "2026-12-03T19:00"
		}
		exec(t, pool, `INSERT INTO meetups (id, position, name, status, organizer, venue, chosen_slot, date, invite_code)
VALUES ($1, $2, $3, $4, 'm-a', $5, $6, $7, $8)`,
			fmt.Sprintf("m-%02d", i), i, fmt.Sprintf("Meetup %02d", i), status, venue, slot, fmt.Sprintf("2026-12-%02d", i), fmt.Sprintf("code-a-%02d", i))
	}
	// Bills: m-01 115.000, m-03 470.000 (500.000 less 30.000), m-04 200.000; the rest have no bill.
	exec(t, pool, `UPDATE meetups SET paid_by = 'm-p', bill_total = 100000, bill_shipping = 10000, bill_tip = 5000 WHERE id = 'm-01'`)
	exec(t, pool, `UPDATE meetups SET paid_by = 'm-p', bill_total = 500000, bill_discount = 30000 WHERE id = 'm-03'`)
	exec(t, pool, `UPDATE meetups SET paid_by = 'm-q', bill_total = 200000 WHERE id = 'm-04'`)

	// B's three meetups at Cà phê Muối.
	for i := 1; i <= 3; i++ {
		exec(t, pool, `INSERT INTO meetups (id, position, name, status, organizer, venue, date, invite_code)
VALUES ($1, 20, $2, 'settled', 'm-b', 'v-muoi', '2026-11-05', $3)`, fmt.Sprintf("b-%d", i), fmt.Sprintf("B meetup %d", i), fmt.Sprintf("code-b-%d", i))
	}

	// Free slots: 15:00 four times, 19:00 once, 00:30 once, and a malformed text that must be skipped.
	exec(t, pool, `INSERT INTO responses (id, position, meetup, member, name, free_slots) VALUES
('r-1', 0, 'm-01', 'm-p', 'Person P', '{2026-12-20T15:00,2026-12-21T19:00}'),
('r-2', 1, 'm-01', NULL, 'Guest 1', '{2026-12-20T15:00}'),
('r-3', 2, 'm-01', NULL, 'Guest 2', '{2026-12-20T15:00}'),
('r-4', 3, 'm-01', NULL, 'Guest 3', '{2026-12-20T15:00}'),
('r-5', 4, 'm-02', NULL, 'Guest 4', '{2026-12-30T00:30,garbage}'),
('r-b', 5, 'b-1', NULL, 'Guest B', '{2026-12-20T09:00}')`)

	// Cups: Bạc xỉu 3+4 = 7, Trà đào 3 in A's meetups; B's meetup orders 9 Trà đào that must not count.
	exec(t, pool, `INSERT INTO orders (id, position, meetup, name, item, qty, amount) VALUES
('o-1', 0, 'm-01', 'Guest 1', 'mi-1', 3, 120000),
('o-2', 1, 'm-02', 'Guest 2', 'mi-1', 4, 160000),
('o-3', 2, 'm-02', 'Guest 3', 'mi-2', 3, 135000),
('o-4', 3, 'b-1', 'Guest B', 'mi-2', 9, 405000)`)

	// P owes 50.000 in m-01 (A organised, P paid) and 20.000 in m-02 (A organised); D owes 50.000 in B's
	// meetup, which A neither organised nor paid for; Q's share is paid.
	exec(t, pool, `INSERT INTO payments (id, position, meetup, member, name, amount, status, paid_at) VALUES
('p-1', 0, 'm-01', 'm-p', 'Person P', 50000, 'unpaid', NULL),
('p-2', 1, 'm-02', 'm-p', 'Person P', 20000, 'unpaid', NULL),
('p-3', 2, 'b-1', 'm-d', 'D', 50000, 'unpaid', NULL),
('p-4', 3, 'm-04', 'm-q', 'Q', 30000, 'paid', now())`)
}

func TestStatsOfAMemberCountOnlyTheirOwnMeetups(t *testing.T) {
	pool := testPool(t)
	seedGroup(t, pool)
	h := server(pool)

	s := statsOf(t, h, "m-a")
	if s.MeetupsTogether != 4 {
		t.Fatalf("meetups together: %d", s.MeetupsTogether)
	}
	if s.UsualStartHour == nil || *s.UsualStartHour != 15 {
		t.Fatalf("usual start: %v", s.UsualStartHour)
	}
	if s.FavouriteVenue == nil || s.FavouriteVenue.Name != "Cà phê Muối" || s.FavouriteVenue.Visits != 7 {
		t.Fatalf("favourite: %+v", s.FavouriteVenue)
	}
	if want := []VenueMeetups{{"v-muoi", "Cà phê Muối", 7}, {"v-hem", "Trà Sữa Hẻm", 4}}; !reflect.DeepEqual(s.Venues, want) {
		t.Fatalf("venues (B's three Muối meetups must not count): %+v", s.Venues)
	}
	if s.MostOrdered == nil || s.MostOrdered.Name != "Bạc xỉu" || s.MostOrdered.Orders != 7 {
		t.Fatalf("most ordered: %+v", s.MostOrdered)
	}
	if want := []DrinkCount{{"mi-1", "Bạc xỉu", 7}, {"mi-2", "Trà đào", 3}}; !reflect.DeepEqual(s.TopDrinks, want) {
		t.Fatalf("drinks (B's nine cups must not count): %+v", s.TopDrinks)
	}

	// 15:00: four ticked slots + two meetups that started then; 19:00: one + one; 00:30 is hour 0, never 17.
	var hours [24]int64
	hours[15], hours[19], hours[0] = 6, 2, 1
	if s.FreeHours != hours {
		t.Fatalf("free hours: %v", s.FreeHours)
	}

	if len(s.Payers) != 2 {
		t.Fatalf("payers (D's debt in B's meetup is not counted): %+v", s.Payers)
	}
	pp, q := s.Payers[0], s.Payers[1]
	if pp.Name != "Person P" || deref(pp.Member) != "m-p" || pp.TimesPaid != 2 || pp.StillOwes != 70000 {
		t.Fatalf("P: %+v", pp)
	}
	if q.Name != "Q" || q.TimesPaid != 1 || q.StillOwes != 0 {
		t.Fatalf("Q: %+v", q)
	}

	b := statsOf(t, h, "m-b")
	if b.MeetupsTogether != 3 || b.FavouriteVenue == nil || b.FavouriteVenue.Visits != 3 || b.MostOrdered == nil || b.MostOrdered.Orders != 9 {
		t.Fatalf("B sees B's: %+v", b)
	}
	if len(b.Payers) != 1 || b.Payers[0].Name != "D" || b.Payers[0].StillOwes != 50000 || b.Payers[0].Member == nil {
		t.Fatalf("B chases D: %+v", b.Payers)
	}
}

func TestAMeetupAMemberAnsweredIsInTheirScope(t *testing.T) {
	pool := testPool(t)
	seedGroup(t, pool)
	h := server(pool)
	exec(t, pool, `INSERT INTO responses (id, position, meetup, member, name) VALUES ('r-a', 9, 'b-1', 'm-a', 'A')`)

	s := statsOf(t, h, "m-a")
	if s.MeetupsTogether != 5 || s.FavouriteVenue.Visits != 8 {
		t.Fatalf("an answered meetup counts: %+v", s)
	}
	// The debt in b-1 is still B's business: A neither organised nor paid for it,
	// so D is listed in the table but owes 0 to A.
	if len(s.Payers) != 3 {
		t.Fatalf("payers: %+v", s.Payers)
	}
	for _, py := range s.Payers {
		if py.Name == "D" && (py.StillOwes != 0 || py.TimesPaid != 0) {
			t.Fatalf("D must read 0 owed: %+v", py)
		}
	}
	if page := historyOf(t, h, "", "m-a"); page.Total != 12 {
		t.Fatalf("history total: %d", page.Total)
	}
}

func TestAMemberWithNoHistoryGetsEmptyFigures(t *testing.T) {
	pool := testPool(t)
	seedGroup(t, pool)
	h := server(pool)

	rec := get(h, "/v1/habits/stats", "m-c")
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json; charset=utf-8") || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	for _, want := range []string{`"usual_start_hour":null`, `"favourite_venue":null`, `"most_ordered":null`, `"venues":[]`, `"top_drinks":[]`, `"payers":[]`, `"free_hours":[` + strings.TrimSuffix(strings.Repeat("0,", 24), ",") + `]`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("missing %s in %s", want, rec.Body)
		}
	}
	page := historyOf(t, h, "", "m-c")
	if page.Total != 0 || page.Items == nil || len(page.Items) != 0 {
		t.Fatalf("history: %+v", page)
	}
}

func TestHistoryPagesNewestFirstAndOnlyTheCallers(t *testing.T) {
	pool := testPool(t)
	seedGroup(t, pool)
	h := server(pool)

	p1 := historyOf(t, h, "?page=1&limit=8", "m-a")
	if p1.Total != 11 || p1.Page != 1 || p1.Limit != 8 || len(p1.Items) != 8 || p1.Items[0].ID != "m-11" || p1.Items[7].ID != "m-04" {
		t.Fatalf("page 1: %+v", ids(p1))
	}
	p2 := historyOf(t, h, "?page=2&limit=8", "m-a")
	if !reflect.DeepEqual(ids(p2), []string{"m-03", "m-02", "m-01"}) || p2.Total != 11 {
		t.Fatalf("page 2: %v", ids(p2))
	}
	if def := historyOf(t, h, "", "m-a"); !reflect.DeepEqual(ids(def), ids(p1)) || def.Limit != 8 {
		t.Fatalf("defaults: %v limit %d", ids(def), def.Limit)
	}

	past := historyOf(t, h, "?page=3&limit=8", "m-a")
	if past.Total != 11 || past.Page != 3 || past.Items == nil || len(past.Items) != 0 {
		t.Fatalf("past the end: %+v", past)
	}
	if clamped := historyOf(t, h, "?limit=500", "m-a"); clamped.Limit != 100 || len(clamped.Items) != 11 {
		t.Fatalf("limit clamp: %d, %d rows", clamped.Limit, len(clamped.Items))
	}

	for _, row := range historyOf(t, h, "?limit=100", "m-a").Items {
		if strings.HasPrefix(row.ID, "b-") {
			t.Fatalf("B's meetup in A's history: %+v", row)
		}
	}
	if b := historyOf(t, h, "", "m-b"); b.Total != 3 || strings.HasPrefix(b.Items[0].ID, "m-") {
		t.Fatalf("B: %v", ids(b))
	}
}

func TestHistoryTotalsAndPayers(t *testing.T) {
	pool := testPool(t)
	seedGroup(t, pool)
	h := server(pool)

	rows := map[string]HistoryRow{}
	for _, r := range historyOf(t, h, "?limit=100", "m-a").Items {
		rows[r.ID] = r
	}
	if r := rows["m-03"]; r.Total == nil || *r.Total != 470000 || deref(r.PaidByName) != "Person P" || deref(r.VenueName) != "Cà phê Muối" || r.Status != "settled" || r.Date != "2026-12-03" {
		t.Fatalf("m-03: %+v", r)
	}
	if r := rows["m-01"]; r.Total == nil || *r.Total != 115000 {
		t.Fatalf("m-01 adds shipping and tip: %+v", r)
	}
	if r := rows["m-05"]; r.Total != nil || r.PaidByName != nil {
		t.Fatalf("a meetup without a split has no total: %+v", r)
	}
	// A bill typed without a payer is not a split.
	exec(t, pool, `UPDATE meetups SET bill_total = 99000 WHERE id = 'm-06'`)
	for _, r := range historyOf(t, h, "?limit=100", "m-a").Items {
		if r.ID == "m-06" && r.Total != nil {
			t.Fatalf("a bill without a payer showed a total: %+v", r)
		}
	}
}

func TestHistorySortsOnTheServer(t *testing.T) {
	pool := testPool(t)
	seedGroup(t, pool)
	h := server(pool)

	if got := ids(historyOf(t, h, "?sort=-total&limit=3", "m-a")); !reflect.DeepEqual(got, []string{"m-03", "m-04", "m-01"}) {
		t.Fatalf("-total: %v", got)
	}
	asc := historyOf(t, h, "?sort=total&limit=100", "m-a")
	if asc.Items[0].Total != nil || asc.Items[7].Total != nil || asc.Items[8].ID != "m-01" || asc.Items[9].ID != "m-04" || asc.Items[10].ID != "m-03" {
		t.Fatalf("total ascending puts the bill-less meetups first: %v", ids(asc))
	}
	if got := ids(historyOf(t, h, "?sort=date&limit=2", "m-a")); !reflect.DeepEqual(got, []string{"m-01", "m-02"}) {
		t.Fatalf("date: %v", got)
	}
	if got := ids(historyOf(t, h, "?sort=name&limit=2", "m-a")); !reflect.DeepEqual(got, []string{"m-01", "m-02"}) {
		t.Fatalf("name: %v", got)
	}
	if got := ids(historyOf(t, h, "?sort=-name&limit=2", "m-a")); !reflect.DeepEqual(got, []string{"m-11", "m-10"}) {
		t.Fatalf("-name: %v", got)
	}
}

func TestUnauthenticatedAndGuestRequestsAre401(t *testing.T) {
	pool := testPool(t)
	h := server(pool)
	for _, target := range []string{"/v1/habits/stats", "/v1/habits/history"} {
		rec := get(h, target, "")
		if rec.Code != http.StatusUnauthorized || problemOf(t, rec).Error.Code != "UNAUTHENTICATED" {
			t.Fatalf("%s: %d %s", target, rec.Code, rec.Body)
		}
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.Header.Set("X-Guest-Token", "some-guest-token")
		guest := httptest.NewRecorder()
		h.ServeHTTP(guest, req)
		if guest.Code != http.StatusUnauthorized {
			t.Fatalf("a guest token is not a member: %d", guest.Code)
		}
	}
	// The session is asked before the query string: a bad query without one is still 401.
	if rec := get(h, "/v1/habits/history?member=m-b", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("%d", rec.Code)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/habits/stats", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST: %d", rec.Code)
	}
}

func TestQueryStringIsValidatedAndUnknownNamesRefused(t *testing.T) {
	pool := testPool(t)
	seedGroup(t, pool)
	h := server(pool)

	cases := []struct{ target, field, code string }{
		{"/v1/habits/history?member=m-b", "member", "UNKNOWN_FIELD"},
		{"/v1/habits/history?organizer=m-b", "organizer", "UNKNOWN_FIELD"},
		{"/v1/habits/history?id=b-1", "id", "UNKNOWN_FIELD"},
		{"/v1/habits/history?pagee=1", "pagee", "UNKNOWN_FIELD"},
		{"/v1/habits/stats?member=m-b", "member", "UNKNOWN_FIELD"},
		{"/v1/habits/history?page=0", "page", "OUT_OF_RANGE"},
		{"/v1/habits/history?page=-2", "page", "OUT_OF_RANGE"},
		{"/v1/habits/history?page=1000001", "page", "OUT_OF_RANGE"},
		{"/v1/habits/history?page=abc", "page", "INVALID_TYPE"},
		{"/v1/habits/history?page=1.5", "page", "INVALID_TYPE"},
		{"/v1/habits/history?limit=0", "limit", "OUT_OF_RANGE"},
		{"/v1/habits/history?limit=-1", "limit", "OUT_OF_RANGE"},
		{"/v1/habits/history?limit=x", "limit", "INVALID_TYPE"},
		{"/v1/habits/history?sort=venue", "sort", "UNKNOWN_FIELD"},
		{"/v1/habits/history?sort=-status", "sort", "UNKNOWN_FIELD"},
		{"/v1/habits/history?sort=date,name", "sort", "UNKNOWN_FIELD"},
		{"/v1/habits/history?sort=%3Bdrop", "sort", "UNKNOWN_FIELD"},
		{"/v1/habits/history?sort=;drop", "", "INVALID_FORMAT"},
		{"/v1/habits/history?sort=date&sort=name", "sort", "TOO_MANY"},
	}
	for _, c := range cases {
		rec := get(h, c.target, "m-a")
		p := problemOf(t, rec)
		if rec.Code != http.StatusUnprocessableEntity || p.Error.Code != "VALIDATION_FAILED" || len(p.Error.Details) == 0 ||
			p.Error.Details[0].Field != c.field || p.Error.Details[0].Code != c.code {
			t.Fatalf("%s: %d %s", c.target, rec.Code, rec.Body)
		}
	}
	// An empty value is treated as absent.
	if page := historyOf(t, h, "?page=&limit=&sort=", "m-a"); page.Limit != 8 || len(page.Items) != 8 {
		t.Fatalf("%+v", page)
	}
}

func TestAFailedStatementIs500NotUnavailable(t *testing.T) {
	pool := testPool(t)
	seedGroup(t, pool)
	h := server(pool)
	exec(t, pool, `ALTER TABLE orders RENAME TO orders_away`)
	rec := get(h, "/v1/habits/stats", "m-a")
	if rec.Code != http.StatusInternalServerError || problemOf(t, rec).Error.Code != "INTERNAL" || strings.Contains(rec.Body.String(), "orders") {
		t.Fatalf("stats: %d %s", rec.Code, rec.Body)
	}
	exec(t, pool, `ALTER TABLE meetups RENAME TO meetups_away`)
	if rec := get(h, "/v1/habits/history", "m-a"); rec.Code != http.StatusInternalServerError || problemOf(t, rec).Error.Code != "INTERNAL" {
		t.Fatalf("history: %d %s", rec.Code, rec.Body)
	}
}

func TestAClosedDatabaseIs503(t *testing.T) {
	pool := testPool(t)
	h := server(pool)
	pool.Close()
	rec := get(h, "/v1/habits/stats", "m-a")
	if rec.Code != http.StatusServiceUnavailable || problemOf(t, rec).Error.Code != "UNAVAILABLE" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestStatsOfFiveHundredMeetupsAnswerWithinASecond(t *testing.T) {
	pool := testPool(t)
	seedGroup(t, pool)
	exec(t, pool, `INSERT INTO meetups (id, position, name, status, organizer, venue, chosen_slot, date, invite_code, paid_by)
SELECT 'p-' || g, g, 'Perf ' || g, 'settled', 'm-a', 'v-muoi', '2026-12-01T15:00', '2026-12-01', 'perf-' || g, 'm-p' FROM generate_series(1, 500) g`)
	exec(t, pool, `INSERT INTO responses (id, position, meetup, name, free_slots)
SELECT 'pr-' || g || '-' || k, 0, 'p-' || g, 'Guest ' || k, ARRAY['2026-12-01T15:00', '2026-12-02T19:00'] FROM generate_series(1, 500) g, generate_series(1, 6) k`)
	exec(t, pool, `INSERT INTO orders (id, position, meetup, name, item, qty, amount)
SELECT 'po-' || g || '-' || k, 0, 'p-' || g, 'Guest ' || k, 'mi-1', 1, 40000 FROM generate_series(1, 500) g, generate_series(1, 8) k`)
	exec(t, pool, `INSERT INTO payments (id, position, meetup, name, amount, status)
SELECT 'pp-' || g || '-' || k, 0, 'p-' || g, 'Guest ' || k, 20000, 'unpaid' FROM generate_series(1, 500) g, generate_series(1, 6) k`)
	h := server(pool)

	start := time.Now()
	s := statsOf(t, h, "m-a")
	if took := time.Since(start); took > time.Second {
		t.Fatalf("stats took %v", took)
	}
	if s.MeetupsTogether != 504 || s.MostOrdered == nil || s.MostOrdered.Orders != 4007 {
		t.Fatalf("figures: %+v", s)
	}
	if len(s.Payers) == 0 || s.Payers[0].StillOwes != 500*20000 {
		t.Fatalf("payers: %+v", s.Payers)
	}
}
