package orders

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/collections"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/migrate"
	"github.com/ThanhNV121097/project-0a04c25e/backend/migrations"
)

const (
	tokGoing = "token-of-a-going-guest"
	tokOut   = "token-of-a-guest-who-is-out"
	tokTwo   = "token-of-a-second-going-guest"
)

type env struct {
	pool *pgxpool.Pool
	h    http.Handler
}

// identify reads who is signed in from X-Test-Member and X-Test-Role.
func identify(r *http.Request) (Caller, error) {
	return Caller{MemberID: r.Header.Get("X-Test-Member"), Role: r.Header.Get("X-Test-Role")}, nil
}

func routes(pool *pgxpool.Pool) http.Handler {
	generic := collections.New(pool, collections.SessionFunc(func(r *http.Request) (collections.Caller, error) {
		c, err := identify(r)
		return collections.Caller{MemberID: c.MemberID, Role: c.Role}, err
	}))
	mux := http.NewServeMux()
	generic.Register(mux)
	New(pool, identify, generic).Register(mux)
	return apikit.RequestID(apikit.PathGuard(mux))
}

// setup is a migrated database of this test's own with one café, one meetup
// and the people the cases need.
func setup(t *testing.T) *env {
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
	schema := fmt.Sprintf("t_%d_", os.Getpid()) + strings.ToLower(strings.ReplaceAll(t.Name(), "/", "_"))
	if len(schema) > 60 {
		schema = schema[:60]
	}
	if _, err := admin.Exec(ctx, strings.Join([]string{`CREATE SCHEMA `, schema}, "")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), strings.Join([]string{`DROP SCHEMA `, schema, ` CASCADE`}, ""))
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
	t.Setenv("UPLOAD_DIR", t.TempDir())
	// In public, so dropping this test's schema never takes the extension the other packages' tests rely on.
	if _, err := admin.Exec(ctx, `CREATE EXTENSION IF NOT EXISTS unaccent SCHEMA public`); err != nil {
		t.Fatal(err)
	}
	fixtures := []string{
		`INSERT INTO members (id, position, name, email, role) VALUES
			('m-linh', 0, 'Linh', 'linh@example.com', 'organizer'), ('m-chi', 1, 'Chi', 'chi@example.com', 'organizer'),
			('m-out', 2, 'Stranger', 'out@example.com', 'organizer'), ('m-admin', 3, 'Admin', 'admin@example.com', 'admin')`,
		`INSERT INTO venues (id, position, name, created_by) VALUES ('v-1', 0, 'Cafe One', 'm-linh'), ('v-2', 1, 'Cafe Two', NULL)`,
		`INSERT INTO menu_items (id, position, venue, name, price_m, price_l) VALUES
			('mi-1', 0, 'v-1', 'Tra sen', 45000, 52000), ('mi-2', 1, 'v-1', 'Milk only', 42000, NULL), ('mi-x', 0, 'v-2', 'Elsewhere', 1000, NULL)`,
		`INSERT INTO meetups (id, position, name, status, organizer, venue, date, invite_code) VALUES
			('m-14', 0, 'Year-end', 'ordering', 'm-linh', 'v-1', '2026-12-30', 'code14'),
			('m-nov', 1, 'No cafe yet', 'surveying', 'm-linh', NULL, '2026-12-30', 'codenov')`,
	}
	for _, q := range fixtures {
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	for i, g := range []struct{ id, name, rsvp, tok string }{
		{"r-g", "Guest Going", "going", tokGoing}, {"r-n", "Guest Out", "not_going", tokOut}, {"r-2", "Guest Two", "going", tokTwo},
	} {
		if _, err := pool.Exec(ctx, `INSERT INTO responses (id, position, meetup, name, rsvp, token_hash) VALUES ($1, $2, 'm-14', $3, $4, $5)`,
			g.id, i, g.name, g.rsvp, hashToken(g.tok)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO responses (id, position, meetup, member, name, rsvp) VALUES ('r-chi', 3, 'm-14', 'm-chi', 'Chi', 'going')`); err != nil {
		t.Fatal(err)
	}
	return &env{pool: pool, h: routes(pool)}
}

func (e *env) do(t *testing.T, method, target string, body any, headers ...string) (int, map[string]any, http.Header) {
	t.Helper()
	var rd io.Reader
	if s, ok := body.(string); ok {
		rd = strings.NewReader(s)
	} else if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, target, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	var out map[string]any
	if rec.Body.Len() > 0 && strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s %s: body is not JSON: %v: %s", method, target, err, rec.Body.String())
		}
	}
	return rec.Code, out, rec.Header()
}

var (
	asGoing = []string{"X-Guest-Token", tokGoing}
	asOut   = []string{"X-Guest-Token", tokOut}
	asChi   = []string{"X-Test-Member", "m-chi", "X-Test-Role", "organizer"}
	asLinh  = []string{"X-Test-Member", "m-linh", "X-Test-Role", "organizer"}
	asOther = []string{"X-Test-Member", "m-out", "X-Test-Role", "organizer"}
	asAdmin = []string{"X-Test-Member", "m-admin", "X-Test-Role", "admin"}
)

func line(extra map[string]any) map[string]any {
	m := map[string]any{"meetup": "m-14", "item": "mi-1", "size": "M", "sugar": "50", "ice": "regular", "note": "", "qty": 1}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

func problem(out map[string]any) (code, field, detail string) {
	e, _ := out["error"].(map[string]any)
	code, _ = e["code"].(string)
	d, _ := e["details"].([]any)
	if len(d) > 0 {
		first, _ := d[0].(map[string]any)
		field, _ = first["field"].(string)
		detail, _ = first["code"].(string)
	}
	return code, field, detail
}

func want(t *testing.T, got int, out map[string]any, status int, code, field, detail string) {
	t.Helper()
	c, f, d := problem(out)
	if got != status || c != code || f != field || d != detail {
		t.Fatalf("got %d %s %s %s, want %d %s %s %s: %v", got, c, f, d, status, code, field, detail, out)
	}
}

func TestAGuestLinePricedByTheServerAndHiddenColumns(t *testing.T) {
	e := setup(t)
	code, out, hdr := e.do(t, http.MethodPost, "/v1/orders", line(map[string]any{"qty": 2, "amount": 1}), asGoing...)
	if code != http.StatusCreated || out["amount"] != float64(90000) || out["qty"] != float64(2) || out["member"] != nil || out["name"] != "Guest Going" {
		t.Fatalf("%d %v", code, out)
	}
	if hdr.Get("Location") != "/v1/orders/"+out["id"].(string) || hdr.Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("headers %v", hdr)
	}
	for _, k := range []string{"response", "token_hash"} {
		if _, has := out[k]; has {
			t.Fatalf("%s leaked: %v", k, out)
		}
	}
	code, out, _ = e.do(t, http.MethodPost, "/v1/orders", line(map[string]any{"size": "L"}), asGoing...)
	if code != http.StatusCreated || out["amount"] != float64(52000) || out["sugar"] != "50" {
		t.Fatalf("size L: %d %v", code, out)
	}
}

func TestValuesAreRefusedNamingTheField(t *testing.T) {
	e := setup(t)
	cases := []struct {
		name   string
		extra  map[string]any
		field  string
		detail string
	}{
		{"note of 121", map[string]any{"note": strings.Repeat("n", 121)}, "note", "TOO_LONG"},
		{"quantity 10", map[string]any{"qty": 10}, "qty", "OUT_OF_RANGE"},
		{"quantity 0", map[string]any{"qty": 0}, "qty", "OUT_OF_RANGE"},
		{"size XL", map[string]any{"size": "XL"}, "size", "NOT_ALLOWED_VALUE"},
		{"sugar 40", map[string]any{"sugar": "40"}, "sugar", "NOT_ALLOWED_VALUE"},
		{"ice extra", map[string]any{"ice": "extra"}, "ice", "NOT_ALLOWED_VALUE"},
		{"size L not offered", map[string]any{"item": "mi-2", "size": "L"}, "size", "NOT_ALLOWED_VALUE"},
		{"item of another café", map[string]any{"item": "mi-x"}, "item", "REF_NOT_FOUND"},
	}
	for _, c := range cases {
		code, out, _ := e.do(t, http.MethodPost, "/v1/orders", line(c.extra), asGoing...)
		want(t, code, out, http.StatusUnprocessableEntity, "VALIDATION_FAILED", c.field, c.detail)
	}
	if code, out, _ := e.do(t, http.MethodPost, "/v1/orders", line(map[string]any{"note": strings.Repeat("n", 120)}), asGoing...); code != http.StatusCreated {
		t.Fatalf("a note of 120 was refused: %d %v", code, out)
	}
	code, out, _ := e.do(t, http.MethodPost, "/v1/orders", line(map[string]any{"qty": "2"}), asGoing...)
	want(t, code, out, http.StatusBadRequest, "MALFORMED_REQUEST", "qty", "INVALID_TYPE")
	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM orders`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("refused lines were stored: %d %v", n, err)
	}
}

func TestIdentityAndUndefinedFields(t *testing.T) {
	e := setup(t)
	code, out, _ := e.do(t, http.MethodPost, "/v1/orders", line(map[string]any{"price": 1}), asGoing...)
	want(t, code, out, http.StatusBadRequest, "MALFORMED_REQUEST", "price", "UNKNOWN_FIELD")
	code, out, _ = e.do(t, http.MethodPost, "/v1/orders", line(nil))
	want(t, code, out, http.StatusUnauthorized, "UNAUTHENTICATED", "", "")
	code, out, _ = e.do(t, http.MethodPost, "/v1/orders", line(nil), "X-Guest-Token", "nobody")
	want(t, code, out, http.StatusForbidden, "PERMISSION_DENIED", "", "")
	code, out, _ = e.do(t, http.MethodPost, "/v1/orders", line(map[string]any{"meetup": "m-none"}), asGoing...)
	want(t, code, out, http.StatusNotFound, "NOT_FOUND", "", "")
	code, out, _ = e.do(t, http.MethodPost, "/v1/orders", line(map[string]any{"item": "mi-none"}), asGoing...)
	want(t, code, out, http.StatusNotFound, "NOT_FOUND", "", "")
	code, out, _ = e.do(t, http.MethodPost, "/v1/orders", line(map[string]any{"meetup": "m-nov"}), asLinh...)
	want(t, code, out, http.StatusConflict, "CONFLICT", "", "VENUE_NOT_LOCKED")
}

func TestOnlyTheOwnerChangesALineAndNotGoingCannotOrder(t *testing.T) {
	e := setup(t)
	code, out, _ := e.do(t, http.MethodPost, "/v1/orders", line(nil), asOut...)
	want(t, code, out, http.StatusForbidden, "PERMISSION_DENIED", "", "NOT_GOING")
	_, made, _ := e.do(t, http.MethodPost, "/v1/orders", line(nil), asGoing...)
	id := made["id"].(string)
	code, out, _ = e.do(t, http.MethodPut, "/v1/orders/"+id, map[string]any{"qty": 3}, asChi...)
	want(t, code, out, http.StatusForbidden, "PERMISSION_DENIED", "", "")
	code, out, _ = e.do(t, http.MethodDelete, "/v1/orders/"+id, nil, asLinh...)
	want(t, code, out, http.StatusForbidden, "PERMISSION_DENIED", "", "")
	code, out, _ = e.do(t, http.MethodDelete, "/v1/orders/"+id, nil, asOther...)
	want(t, code, out, http.StatusNotFound, "NOT_FOUND", "", "")
	code, out, _ = e.do(t, http.MethodPut, "/v1/orders/"+id, map[string]any{"meetup": "m-14"}, asGoing...)
	want(t, code, out, http.StatusBadRequest, "MALFORMED_REQUEST", "meetup", "UNKNOWN_FIELD")
	if _, got, _ := e.do(t, http.MethodGet, "/v1/orders/"+id, nil, asChi...); got["qty"] != float64(1) || got["amount"] != float64(45000) {
		t.Fatalf("the line changed: %v", got)
	}
	code, out, _ = e.do(t, http.MethodPut, "/v1/orders/"+id, map[string]any{"qty": 3}, asGoing...)
	if code != http.StatusOK || out["qty"] != float64(3) || out["amount"] != float64(135000) {
		t.Fatalf("own change: %d %v", code, out)
	}
	if code, _, _ := e.do(t, http.MethodDelete, "/v1/orders/"+id, nil, asGoing...); code != http.StatusNoContent {
		t.Fatalf("own delete: %d", code)
	}
	if code, _, _ := e.do(t, http.MethodGet, "/v1/orders/"+id, nil, asGoing...); code != http.StatusNotFound {
		t.Fatalf("a deleted line still reads: %d", code)
	}
	// An Admin goes on to the registry on the same path.
	_, again, _ := e.do(t, http.MethodPost, "/v1/orders", line(nil), asGoing...)
	if code, _, _ := e.do(t, http.MethodDelete, "/v1/orders/"+again["id"].(string), nil, asAdmin...); code != http.StatusNoContent {
		t.Fatalf("an Admin could not delete: %d", code)
	}
}

func TestLockIsFinalAndFreezesEveryWrite(t *testing.T) {
	e := setup(t)
	_, mine, _ := e.do(t, http.MethodPost, "/v1/orders", line(nil), asGoing...)
	id := mine["id"].(string)
	code, out, _ := e.do(t, http.MethodPost, "/v1/meetups/m-14/order-lock", `{}`, asChi...)
	want(t, code, out, http.StatusForbidden, "PERMISSION_DENIED", "", "")
	code, out, _ = e.do(t, http.MethodPost, "/v1/meetups/m-14/order-lock", `{}`, asGoing...)
	want(t, code, out, http.StatusForbidden, "PERMISSION_DENIED", "", "")
	code, out, _ = e.do(t, http.MethodPost, "/v1/meetups/m-14/order-lock", `{}`, asOther...)
	want(t, code, out, http.StatusNotFound, "NOT_FOUND", "", "")
	code, out, _ = e.do(t, http.MethodPost, "/v1/meetups/m-14/order-lock", `{}`)
	want(t, code, out, http.StatusUnauthorized, "UNAUTHENTICATED", "", "")
	code, out, _ = e.do(t, http.MethodPost, "/v1/meetups/m-nov/order-lock", `{}`, asLinh...)
	want(t, code, out, http.StatusConflict, "CONFLICT", "", "VENUE_NOT_LOCKED")
	code, out, _ = e.do(t, http.MethodPost, "/v1/meetups/m-14/order-lock", `{"orders_locked":false}`, asLinh...)
	want(t, code, out, http.StatusBadRequest, "MALFORMED_REQUEST", "orders_locked", "UNKNOWN_FIELD")
	for i := 0; i < 2; i++ {
		code, out, _ = e.do(t, http.MethodPost, "/v1/meetups/m-14/order-lock", nil, asLinh...)
		if code != http.StatusOK || out["orders_locked"] != true || out["status"] != "ordering" {
			t.Fatalf("lock %d: %d %v", i+1, code, out)
		}
	}
	locked := "Orders are locked. Ask the organizer if something has to change."
	for _, c := range []struct {
		method, target string
		body           any
	}{
		{http.MethodPost, "/v1/orders", line(nil)},
		{http.MethodPut, "/v1/orders/" + id, map[string]any{"qty": 2}},
		{http.MethodDelete, "/v1/orders/" + id, nil},
	} {
		code, out, _ = e.do(t, c.method, c.target, c.body, asGoing...)
		want(t, code, out, http.StatusConflict, "CONFLICT", "", "ORDERS_LOCKED")
		if m := out["error"].(map[string]any)["message"]; m != locked {
			t.Fatalf("%s says %q", c.method, m)
		}
	}
	// Another person's line on a locked meetup is still 403, not 409.
	code, out, _ = e.do(t, http.MethodDelete, "/v1/orders/"+id, nil, asChi...)
	want(t, code, out, http.StatusForbidden, "PERMISSION_DENIED", "", "")
}

func TestTheFirstDrinkOfALockedMeetupMovesItToOrdering(t *testing.T) {
	e := setup(t)
	if _, err := e.pool.Exec(context.Background(), `UPDATE meetups SET status = 'locked' WHERE id = 'm-14'`); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := e.do(t, http.MethodPost, "/v1/orders", line(nil), asGoing...); code != http.StatusCreated {
		t.Fatalf("%d %v", code, out)
	}
	var status string
	var locked bool
	if err := e.pool.QueryRow(context.Background(), `SELECT status, orders_locked FROM meetups WHERE id = 'm-14'`).Scan(&status, &locked); err != nil || status != "ordering" || locked {
		t.Fatalf("%s %v %v", status, locked, err)
	}
}

func TestTwoFirstDrinksAtOnceDoNotDeadlock(t *testing.T) {
	e := setup(t)
	if _, err := e.pool.Exec(context.Background(), `UPDATE meetups SET status = 'locked' WHERE id = 'm-14'`); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i, tok := range []string{tokGoing, tokTwo} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			code, _, _ := e.do(t, http.MethodPost, "/v1/orders", line(nil), "X-Guest-Token", tok)
			codes[i] = code
		}()
	}
	wg.Wait()
	if codes[0] != http.StatusCreated || codes[1] != http.StatusCreated {
		t.Fatalf("answers %v", codes)
	}
}

func TestSummaryTotalsAndWhoIsStillToOrder(t *testing.T) {
	e := setup(t)
	e.do(t, http.MethodPost, "/v1/orders", line(map[string]any{"qty": 2}), asGoing...)
	e.do(t, http.MethodPost, "/v1/orders", line(map[string]any{"size": "L"}), asChi...)
	code, out, _ := e.do(t, http.MethodGet, "/v1/meetups/m-14/order-summary", nil, asChi...)
	if code != http.StatusOK || out["lines"] != float64(2) || out["drinks_ordered"] != float64(3) || out["order_total"] != float64(142000) ||
		out["going"] != float64(4) || out["people_ordered"] != float64(2) || out["orders_locked"] != false {
		t.Fatalf("%d %v", code, out)
	}
	waiting := out["still_to_order"].([]any)
	if len(waiting) != 2 || waiting[0].(map[string]any)["name"] != "Guest Two" || waiting[1].(map[string]any)["person_key"] != "member:m-linh" {
		t.Fatalf("still to order: %v", waiting)
	}
	people := out["by_person"].([]any)
	if len(people) != 2 || people[0].(map[string]any)["name"] != "Guest Going" || people[0].(map[string]any)["amount"] != float64(90000) ||
		people[1].(map[string]any)["person_key"] != "member:m-chi" {
		t.Fatalf("by person: %v", people)
	}
	drinks := out["by_drink"].([]any)
	if d := drinks[0].(map[string]any); len(drinks) != 1 || d["m"] != float64(2) || d["l"] != float64(1) || d["qty"] != float64(3) || d["amount"] != float64(142000) {
		t.Fatalf("by drink: %v", drinks)
	}
	code, out, _ = e.do(t, http.MethodGet, "/v1/meetups/m-14/order-summary", nil)
	want(t, code, out, http.StatusUnauthorized, "UNAUTHENTICATED", "", "")
	code, out, _ = e.do(t, http.MethodGet, "/v1/meetups/m-14/order-summary", nil, asOther...)
	want(t, code, out, http.StatusNotFound, "NOT_FOUND", "", "")
	code, out, _ = e.do(t, http.MethodGet, "/v1/meetups/m-99999/order-summary", nil, asLinh...)
	want(t, code, out, http.StatusNotFound, "NOT_FOUND", "", "")
	// The organizer's own cup counts: an organizer with no answer is Going.
	e.do(t, http.MethodPost, "/v1/orders", line(nil), asLinh...)
	_, out, _ = e.do(t, http.MethodGet, "/v1/meetups/m-14/order-summary", nil, asLinh...)
	if out["people_ordered"] != float64(3) || len(out["still_to_order"].([]any)) != 1 {
		t.Fatalf("the organizer's line is not counted: %v", out)
	}
}

func TestAMenuGrowsOnlyForTheOrganizerOfACafeTheyAdded(t *testing.T) {
	e := setup(t)
	body := map[string]any{"venue": "v-1", "name": " Matcha latte ", "price_m": 55000, "price_l": 65000}
	code, out, hdr := e.do(t, http.MethodPost, "/v1/menu_items", body, asLinh...)
	if code != http.StatusCreated || out["name"] != "Matcha latte" || out["price_l"] != float64(65000) || out["kind"] != "other" ||
		hdr.Get("Location") != "/v1/menu_items/"+out["id"].(string) {
		t.Fatalf("%d %v %v", code, out, hdr)
	}
	var position int
	if err := e.pool.QueryRow(context.Background(), `SELECT position FROM menu_items WHERE id = $1`, out["id"]).Scan(&position); err != nil || position != 2 {
		t.Fatalf("position %d %v", position, err)
	}
	code, out, _ = e.do(t, http.MethodPost, "/v1/menu_items", map[string]any{"venue": "v-1", "name": "Oat", "price_m": 10000}, asLinh...)
	if code != http.StatusCreated || out["price_l"] != nil {
		t.Fatalf("no L price: %d %v", code, out)
	}
	for _, c := range []struct {
		body   map[string]any
		field  string
		detail string
	}{
		{map[string]any{"venue": "v-1", "name": "", "price_m": 1000}, "name", "REQUIRED"},
		{map[string]any{"venue": "v-1", "name": "x", "price_m": 0}, "price_m", "OUT_OF_RANGE"},
		{map[string]any{"venue": "v-1", "name": "x"}, "price_m", "REQUIRED"},
		{map[string]any{"venue": "v-1", "name": "x", "price_m": 1000, "price_l": 10000000}, "price_l", "OUT_OF_RANGE"},
		{map[string]any{"venue": "v-1", "name": strings.Repeat("n", 81), "price_m": 1000}, "name", "TOO_LONG"},
	} {
		code, out, _ = e.do(t, http.MethodPost, "/v1/menu_items", c.body, asLinh...)
		want(t, code, out, http.StatusUnprocessableEntity, "VALIDATION_FAILED", c.field, c.detail)
	}
	code, out, _ = e.do(t, http.MethodPost, "/v1/menu_items", map[string]any{"venue": "v-2", "name": "x", "price_m": 1000}, asLinh...)
	want(t, code, out, http.StatusForbidden, "PERMISSION_DENIED", "", "")
	code, out, _ = e.do(t, http.MethodPost, "/v1/menu_items", map[string]any{"venue": "v-1", "name": "x", "price_m": 1000}, asChi...)
	want(t, code, out, http.StatusForbidden, "PERMISSION_DENIED", "", "")
	code, out, _ = e.do(t, http.MethodPost, "/v1/menu_items", map[string]any{"venue": "v-none", "name": "x", "price_m": 1000}, asLinh...)
	want(t, code, out, http.StatusNotFound, "NOT_FOUND", "", "")
	code, out, _ = e.do(t, http.MethodPost, "/v1/menu_items", map[string]any{"venue": "v-1", "name": "x", "price_m": 1000}, asGoing...)
	want(t, code, out, http.StatusUnauthorized, "UNAUTHENTICATED", "", "")
	// A café of the organizer's own that no meetup of theirs uses.
	if _, err := e.pool.Exec(context.Background(), `INSERT INTO venues (id, position, name, created_by) VALUES ('v-3', 2, 'Unused', 'm-linh')`); err != nil {
		t.Fatal(err)
	}
	code, out, _ = e.do(t, http.MethodPost, "/v1/menu_items", map[string]any{"venue": "v-3", "name": "x", "price_m": 1000}, asLinh...)
	want(t, code, out, http.StatusForbidden, "PERMISSION_DENIED", "", "")
}

func TestReadingLinesIsForTheMeetupsPeople(t *testing.T) {
	e := setup(t)
	_, made, _ := e.do(t, http.MethodPost, "/v1/orders", line(nil), asGoing...)
	code, out, _ := e.do(t, http.MethodGet, "/v1/orders?meetup=m-14", nil)
	want(t, code, out, http.StatusUnauthorized, "UNAUTHENTICATED", "", "")
	code, out, _ = e.do(t, http.MethodGet, "/v1/orders?meetup=m-14", nil, asOther...)
	want(t, code, out, http.StatusNotFound, "NOT_FOUND", "", "")
	code, out, _ = e.do(t, http.MethodGet, "/v1/orders", nil, asChi...)
	want(t, code, out, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "meetup", "REQUIRED")
	for _, who := range [][]string{asChi, asLinh, asGoing} {
		code, out, _ = e.do(t, http.MethodGet, "/v1/orders?meetup=m-14&limit=100", nil, who...)
		items, _ := out["items"].([]any)
		if code != http.StatusOK || len(items) != 1 || items[0].(map[string]any)["id"] != made["id"] {
			t.Fatalf("%v: %d %v", who, code, out)
		}
		if _, has := items[0].(map[string]any)["response"]; has {
			t.Fatalf("response leaked: %v", items[0])
		}
	}
	code, out, _ = e.do(t, http.MethodGet, "/v1/orders/"+made["id"].(string), nil, asOther...)
	want(t, code, out, http.StatusNotFound, "NOT_FOUND", "", "")
}

func TestADatabaseThatRefusesAnOrderAnswers503(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), "postgres://nobody:nothing@127.0.0.1:1/none?sslmode=disable&connect_timeout=2")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	e := &env{pool: pool, h: routes(pool)}
	code, out, _ := e.do(t, http.MethodPost, "/v1/orders", line(nil), asGoing...)
	want(t, code, out, http.StatusServiceUnavailable, "UNAVAILABLE", "", "")
	if strings.Contains(fmt.Sprint(out), "127.0.0.1") {
		t.Fatalf("the host leaked: %v", out)
	}
	code, out, _ = e.do(t, http.MethodPost, "/v1/orders", line(nil), asChi...)
	want(t, code, out, http.StatusServiceUnavailable, "UNAVAILABLE", "", "")
}
