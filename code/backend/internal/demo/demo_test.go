package demo_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/demo"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/migrate"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/seed"
	"github.com/ThanhNV121097/project-0a04c25e/backend/migrations"
)

// database is a migrated database of this test's own, seeded with the banks the
// production seed carries, holding an organizer and an admin that can sign in.
func database(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = admin.Exec(ctx, `CREATE EXTENSION IF NOT EXISTS unaccent SCHEMA public`)
	schema := fmt.Sprintf("t_%d", os.Getpid()) + strings.ToLower(strings.ReplaceAll(t.Name(), "/", "_"))
	if len(schema) > 60 {
		schema = schema[:60]
	}
	if _, err := admin.Exec(ctx, `CREATE SCHEMA `+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), `DROP SCHEMA `+schema+` CASCADE`)
		admin.Close()
	})
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := migrate.Up(ctx, pool, migrations.Files); err != nil {
		t.Fatal(err)
	}
	if err := seed.Run(ctx, pool, seed.Options{}); err != nil {
		t.Fatal(err)
	}
	for i, role := range []string{"admin", "organizer"} {
		if _, err := pool.Exec(ctx, `
INSERT INTO members (id, position, name, email, password_hash, role) VALUES ($1, $2, $3, $4, 'x', $5)`,
			"acct-"+role, i, strings.ToUpper(role[:1])+role[1:], role+"@example.test", role); err != nil {
			t.Fatal(err)
		}
	}
	return pool
}

func count(t *testing.T, pool *pgxpool.Pool, q string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return n
}

// Every demo record points at somebody who exists and is the organizer's or a
// made-up member's: nothing floats.
func TestTheDemoSetIsConsistentAndOwnedByRealAccounts(t *testing.T) {
	pool := database(t)
	ctx := context.Background()
	rep, err := demo.Load(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"meetups", "responses", "orders", "payments", "venues", "menu_items", "members"} {
		if rep.Added[c] == 0 {
			t.Errorf("nothing was added to %s", c)
		}
	}
	// Every stage is there, so every screen has something to show.
	for _, stage := range []string{"surveying", "locked", "ordering", "split", "settled"} {
		if count(t, pool, `SELECT count(*) FROM meetups WHERE status = $1 AND source = 'demo'`, stage) == 0 {
			t.Errorf("no demo meetup at %s", stage)
		}
	}
	// Both real accounts own meetups, so both roles see a full screen.
	for _, id := range []string{"acct-organizer", "acct-admin"} {
		if count(t, pool, `SELECT count(*) FROM meetups WHERE organizer = $1`, id) == 0 {
			t.Errorf("%s organizes nothing", id)
		}
	}
	// No dangling person or item anywhere (the foreign keys hold; these also
	// catch a NULL where a person was meant).
	for name, q := range map[string]string{
		"an order whose person did not answer the survey": `SELECT count(*) FROM orders o WHERE NOT EXISTS (
			SELECT 1 FROM responses r WHERE r.id = o.response AND r.meetup = o.meetup)`,
		"an order from somebody who is not going": `SELECT count(*) FROM orders o JOIN responses r ON r.id = o.response WHERE r.rsvp <> 'going'`,
		"a payment whose person ordered nothing": `SELECT count(*) FROM payments p WHERE NOT EXISTS (
			SELECT 1 FROM orders o WHERE o.meetup = p.meetup AND (o.member = p.member OR o.response = p.response))`,
		"an order for a drink from another venue": `SELECT count(*) FROM orders o JOIN meetups m ON m.id = o.meetup
			JOIN menu_items i ON i.id = o.item WHERE i.venue IS DISTINCT FROM m.venue`,
		"a meetup past surveying without a venue": `SELECT count(*) FROM meetups WHERE status <> 'surveying' AND (venue IS NULL OR chosen_slot IS NULL)`,
		"a made-up member who can sign in":        `SELECT count(*) FROM members WHERE source = 'demo' AND password_hash IS NOT NULL`,
		"a bank written onto somebody":            `SELECT count(*) FROM members WHERE bank_bin IS NOT NULL OR account_no IS NOT NULL OR account_name IS NOT NULL`,
	} {
		if n := count(t, pool, q); n != 0 {
			t.Errorf("%d: %s", n, name)
		}
	}
	// The money adds up: what is owed is what the bill says, to the dong.
	rows, err := pool.Query(ctx, `
SELECT m.id, GREATEST(0, m.bill_total + m.bill_shipping - m.bill_discount + m.bill_tip), COALESCE(sum(p.amount), 0)
FROM meetups m JOIN payments p ON p.meetup = m.id GROUP BY m.id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	seen := 0
	for rows.Next() {
		var id string
		var grand, shares int64
		if err := rows.Scan(&id, &grand, &shares); err != nil {
			t.Fatal(err)
		}
		seen++
		if grand != shares {
			t.Errorf("%s: shares add up to %d, the bill is %d", id, shares, grand)
		}
	}
	if seen < 2 {
		t.Errorf("only %d meetups have payments", seen)
	}
	// The settled meetup is paid in full; the one being split is not.
	if count(t, pool, `SELECT count(*) FROM payments WHERE meetup = 'demo-meetup-5' AND status <> 'paid'`) != 0 {
		t.Error("a settled meetup has an unpaid share")
	}
	if count(t, pool, `SELECT count(*) FROM payments WHERE meetup = 'demo-meetup-4' AND status = 'unpaid'`) == 0 {
		t.Error("the meetup being split has nothing left to collect")
	}
}

func TestLoadingTwiceAddsNothingTheSecondTime(t *testing.T) {
	pool := database(t)
	ctx := context.Background()
	if _, err := demo.Load(ctx, pool); err != nil {
		t.Fatal(err)
	}
	before, _ := demo.Counts(ctx, pool)
	rep, err := demo.Load(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	for c, n := range rep.Added {
		if n != 0 {
			t.Errorf("the second load added %d to %s", n, c)
		}
	}
	after, _ := demo.Counts(ctx, pool)
	if fmt.Sprint(before.Collections) != fmt.Sprint(after.Collections) {
		t.Errorf("counts moved: %v -> %v", before.Collections, after.Collections)
	}
}

// Clear takes out the meetups and what hangs off them and the made-up members,
// and nothing else: banks, venues, menus and the accounts that sign in stay.
func TestClearKeepsOnlyMasterData(t *testing.T) {
	pool := database(t)
	ctx := context.Background()
	if _, err := demo.Load(ctx, pool); err != nil {
		t.Fatal(err)
	}
	// A real meetup somebody made is cleared too: the admin was asked to confirm.
	if _, err := pool.Exec(ctx, `
INSERT INTO meetups (position, name, organizer, date, invite_code) VALUES (99, 'Real one', 'acct-organizer', '2026-01-01', 'real-1')`); err != nil {
		t.Fatal(err)
	}
	banks := count(t, pool, `SELECT count(*) FROM banks`)
	venues := count(t, pool, `SELECT count(*) FROM venues`)
	items := count(t, pool, `SELECT count(*) FROM menu_items`)

	rep, err := demo.Clear(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Removed["meetups"] != 6 {
		t.Errorf("removed %d meetups, want 6 (5 demo and 1 real)", rep.Removed["meetups"])
	}
	for _, c := range []string{"meetups", "responses", "orders", "payments"} {
		if n := count(t, pool, `SELECT count(*) FROM `+c); n != 0 {
			t.Errorf("%d left in %s", n, c)
		}
	}
	if n := count(t, pool, `SELECT count(*) FROM members WHERE source = 'demo'`); n != 0 {
		t.Errorf("%d made-up members left", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM members WHERE id IN ('acct-admin','acct-organizer')`); n != 2 {
		t.Errorf("the accounts that sign in were cleared: %d left", n)
	}
	if count(t, pool, `SELECT count(*) FROM banks`) != banks || count(t, pool, `SELECT count(*) FROM venues`) != venues ||
		count(t, pool, `SELECT count(*) FROM menu_items`) != items {
		t.Error("master data was touched")
	}
}

// The boot seed runs once, and a cleared site is not filled again by a restart.
func TestSeedRunsOnceAndAClearedSiteStaysCleared(t *testing.T) {
	pool := database(t)
	ctx := context.Background()
	if err := demo.Seed(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if count(t, pool, `SELECT count(*) FROM meetups`) == 0 {
		t.Fatal("the first start loaded nothing")
	}
	if _, err := demo.Clear(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := demo.Seed(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if n := count(t, pool, `SELECT count(*) FROM meetups`); n != 0 {
		t.Errorf("a restart filled a cleared site again: %d meetups", n)
	}
}

func TestASiteWithNoAccountWaitsAndDoesNotFailTheBoot(t *testing.T) {
	pool := database(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `DELETE FROM members`); err != nil {
		t.Fatal(err)
	}
	if err := demo.Seed(ctx, pool); err != nil {
		t.Fatalf("a boot with no account failed: %v", err)
	}
	if count(t, pool, `SELECT count(*) FROM seed_runs WHERE name = $1`, demo.RunName) != 0 {
		t.Error("the run was recorded though nothing was loaded: it would never load")
	}
}

func asker(role string) demo.Identify {
	return func(r *http.Request) (demo.Caller, error) {
		if role == "" {
			return demo.Caller{}, nil
		}
		return demo.Caller{MemberID: "acct-" + role, Role: role}, nil
	}
}

func call(h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// Only an admin may load or clear, and clearing needs the word typed.
func TestOnlyAnAdminMayChangeTheDataAndClearingNeedsTheWord(t *testing.T) {
	pool := database(t)
	for role, want := range map[string]int{"": 401, "organizer": 403, "admin": 200} {
		mux := http.NewServeMux()
		demo.New(pool, asker(role)).Register(mux)
		for _, route := range []string{"GET /v1/admin/demo", "POST /v1/admin/demo/load"} {
			parts := strings.SplitN(route, " ", 2)
			if got := call(mux, parts[0], parts[1], "").Code; got != want {
				t.Errorf("%s as %q: %d, want %d", route, role, got, want)
			}
		}
		got := call(mux, "POST", "/v1/admin/demo/clear", `{"confirm":"CLEAR"}`).Code
		if role != "admin" && got != want {
			t.Errorf("clear as %q: %d, want %d", role, got, want)
		}
	}
	mux := http.NewServeMux()
	demo.New(pool, asker("admin")).Register(mux)
	before := count(t, pool, `SELECT count(*) FROM meetups`)
	for body, want := range map[string]int{``: 400, `{"confirm":"CLEAR","extra":1}`: 400, `{}`: 422, `{"confirm":"clear"}`: 422, `{"confirm":"yes"}`: 422} {
		if got := call(mux, "POST", "/v1/admin/demo/clear", body).Code; got != want {
			t.Errorf("clear with %q: %d, want %d", body, got, want)
		}
	}
	if count(t, pool, `SELECT count(*) FROM meetups`) != before {
		t.Error("a refused clear removed something")
	}
	if got := call(mux, "POST", "/v1/admin/demo/clear", `{"confirm":"CLEAR"}`).Code; got != 200 {
		t.Errorf("clear with the word: %d", got)
	}
}

// The schema says which collections are master data and Clear keeps them: the
// two must name the same ones (members are kept for another reason — they are
// the accounts that sign in — and are not flagged).
func TestTheSchemaAndClearAgreeWhatMasterDataIs(t *testing.T) {
	raw, err := os.ReadFile("../../../frontend/src/data/schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Collections map[string]struct {
			Master bool `json:"master"`
		} `json:"collections"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	kept := map[string]bool{}
	for _, c := range demo.Master {
		if c != "members" {
			kept[c] = true
		}
	}
	for name, c := range doc.Collections {
		if c.Master != kept[name] {
			t.Errorf("%s: schema master=%v, Clear keeps it=%v", name, c.Master, kept[name])
		}
	}
}
