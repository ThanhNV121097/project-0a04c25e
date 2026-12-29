package collections_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/collections"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/migrate"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/seed"
	"github.com/ThanhNV121097/project-0a04c25e/backend/migrations"
	seeddata "github.com/ThanhNV121097/project-0a04c25e/backend/seed"
)

// env is a migrated, seeded database of this test's own and the routes on it.
type env struct {
	pool *pgxpool.Pool
	h    http.Handler
}

// layered opens a name from the first of its file systems that has it.
type layered []fs.FS

func (l layered) Open(name string) (fs.File, error) {
	for _, f := range l {
		file, err := f.Open(name)
		if err == nil || !errors.Is(err, fs.ErrNotExist) {
			return file, err
		}
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

// fixtures are the design's examples (internal/seed/testdata) and the banks the
// production seed carries. The production seed itself holds no examples.
var fixtures = layered{os.DirFS("../seed/testdata"), seeddata.Files}

// setup is a database seeded with the fixtures.
func setup(t *testing.T) *env {
	t.Helper()
	return setupWith(t, fixtures)
}

// setupWith makes a schema of its own, applies the migrations there and seeds it from
// files (nil is the production seed). The test reads who is calling from X-Test-Role
// and X-Test-Member.
func setupWith(t *testing.T, files fs.FS) *env {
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
	// Kept in public: an extension made inside one test's schema goes with it, and the
	// packages' tests share a database.
	_, _ = admin.Exec(ctx, `CREATE EXTENSION IF NOT EXISTS unaccent SCHEMA public`)
	schema := fmt.Sprintf("t_%d", os.Getpid()) + strings.ToLower(strings.ReplaceAll(t.Name(), "/", "_"))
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
	if err := seed.Run(ctx, pool, seed.Options{Files: files}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("UPLOAD_DIR", t.TempDir())
	api := collections.New(pool, collections.SessionFunc(func(r *http.Request) (collections.Caller, error) {
		return collections.Caller{MemberID: r.Header.Get("X-Test-Member"), Role: r.Header.Get("X-Test-Role")}, nil
	}))
	mux := http.NewServeMux()
	api.Register(mux)
	return &env{pool: pool, h: apikit.RequestID(apikit.PathGuard(mux))}
}

// anonymous marks a request as made with no session, so that `do` leaves it so.
var anonymous = []string{"X-Test-Anonymous", "1"}

func readsAReferenceList(target string) bool {
	for _, name := range []string{"/v1/venues", "/v1/menu_items", "/v1/banks"} {
		if strings.HasPrefix(target, name) {
			return true
		}
	}
	return false
}

var asAdmin = []string{"X-Test-Role", "admin", "X-Test-Member", "m-minh"}

// do sends one request; body, when not nil, is JSON.
func (e *env) do(t *testing.T, method, target string, body any, headers ...string) (int, map[string]any, http.Header) {
	t.Helper()
	var rd io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, target, rd)
	// The reference lists answer only a signed-in caller, and most of these
	// tests are about how a list behaves, not who may read it: a plain read of
	// one is made as a member unless the test says it is anonymous.
	if len(headers) == 0 && method == http.MethodGet && readsAReferenceList(target) {
		headers = []string{"X-Test-Role", "member", "X-Test-Member", "m-an"}
	}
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

func items(t *testing.T, out map[string]any) []map[string]any {
	t.Helper()
	raw, _ := out["items"].([]any)
	res := make([]map[string]any, 0, len(raw))
	for _, r := range raw {
		res = append(res, r.(map[string]any))
	}
	return res
}

func ids(rows []map[string]any) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r["id"].(string))
	}
	return out
}

func seedRecords(t *testing.T, name string) []map[string]any {
	t.Helper()
	raw, err := fs.ReadFile(fixtures, name+".json")
	if err != nil {
		t.Fatal(err)
	}
	var out []map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func errorField(out map[string]any) string {
	e, _ := out["error"].(map[string]any)
	d, _ := e["details"].([]any)
	if len(d) == 0 {
		return ""
	}
	f, _ := d[0].(map[string]any)["field"].(string)
	return f
}

func list(t *testing.T, e *env, target string, headers ...string) (int, map[string]any) {
	t.Helper()
	code, out, _ := e.do(t, http.MethodGet, target, nil, headers...)
	return code, out
}

func TestEveryCollectionIsSeededWithoutLoss(t *testing.T) {
	e := setup(t)
	for _, name := range []string{"banks", "meetups", "members", "menu_items", "orders", "payments", "responses", "venues"} {
		target := "/v1/" + name + "?limit=100"
		if name == "meetups" || name == "responses" || name == "payments" { // read by their organizer and owner, or an Admin asking for all
			target += "&scope=all"
		}
		code, out := list(t, e, target, asAdmin...)
		if code != http.StatusOK {
			t.Fatalf("%s: %d", name, code)
		}
		want := seedRecords(t, name)
		if int(out["total"].(float64)) != len(want) {
			t.Errorf("%s: total %v, file has %d", name, out["total"], len(want))
		}
		got, file := ids(items(t, out)), ids(want)
		if name == "meetups" { // the meetups list is newest day first, not the file's order
			sort.Strings(got)
			sort.Strings(file)
		}
		if strings.Join(got, ",") != strings.Join(file, ",") {
			t.Errorf("%s: order %v, file order %v", name, got, file)
		}
	}
}

func TestProductionSeedHoldsOnlyTheBanks(t *testing.T) {
	e := setupWith(t, nil)
	for _, name := range []string{"banks", "meetups", "members", "menu_items", "orders", "payments", "responses", "venues"} {
		target := "/v1/" + name + "?limit=100"
		if name == "meetups" || name == "responses" || name == "payments" {
			target += "&scope=all"
		}
		code, out := list(t, e, target, asAdmin...)
		if code != http.StatusOK {
			t.Fatalf("%s: %d", name, code)
		}
		want := 0
		if name == "banks" {
			want = len(seedRecords(t, name))
		}
		if int(out["total"].(float64)) != want {
			t.Errorf("%s: total %v, want %d", name, out["total"], want)
		}
	}
}

func TestSeededRecordsKeepTheirValues(t *testing.T) {
	e := setup(t)
	_, item, _ := e.do(t, http.MethodGet, "/v1/menu_items/mi-hx-4", nil)
	if item["price_m"] != float64(45000) || item["name"] != "Trà đào cam sả" || item["_source"] != "assumed" {
		t.Errorf("menu item changed: %v", item)
	}
	_, meetup, _ := e.do(t, http.MethodGet, "/v1/meetups/m-14", nil, asAdmin...)
	if meetup["invited"] != float64(7) || meetup["venue"] != "v-tra-chieu" {
		t.Errorf("meetup changed: %v", meetup)
	}
	if _, ok := meetup["venue_options"].([]any); !ok {
		t.Errorf("a list field is not an array: %v", meetup["venue_options"])
	}
	_, member, _ := e.do(t, http.MethodGet, "/v1/members/m-linh", nil)
	if member["avatar"] != "/images/avatar-linh.webp" {
		t.Errorf("avatar changed: %v", member["avatar"])
	}
	_, order, _ := e.do(t, http.MethodGet, "/v1/orders/o-13-an", nil)
	if order["amount"] != float64(52000) {
		t.Errorf("seeded order not priced at size L: %v", order["amount"])
	}
	if code, _, _ := e.do(t, http.MethodGet, "/v1/meetups/nope", nil, asAdmin...); code != http.StatusNotFound {
		t.Errorf("unknown id: %d", code)
	}
	if code, _, _ := e.do(t, http.MethodGet, "/v1/nothings", nil); code != http.StatusNotFound {
		t.Errorf("unknown collection: %d", code)
	}
}

func TestPagingFiltersAndRanges(t *testing.T) {
	e := setup(t)
	_, out := list(t, e, "/v1/venues?page=1&limit=3")
	if len(items(t, out)) != 3 || out["total"] != float64(4) || out["page"] != float64(1) || out["limit"] != float64(3) {
		t.Errorf("paging: %v", out)
	}
	_, out = list(t, e, "/v1/menu_items?limit=1000")
	if out["limit"] != float64(100) || len(items(t, out)) != 21 {
		t.Errorf("limit cap: limit %v, %d items", out["limit"], len(items(t, out)))
	}
	_, out = list(t, e, "/v1/venues?page=5&limit=3")
	if len(items(t, out)) != 0 || out["total"] != float64(4) {
		t.Errorf("past the last page: %v", out)
	}
	count := func(match func(map[string]any) bool) float64 {
		n := 0
		for _, r := range seedRecords(t, "meetups") {
			if match(r) {
				n++
			}
		}
		return float64(n)
	}
	_, out = list(t, e, "/v1/meetups?status=locked&scope=all&limit=100", asAdmin...)
	if out["total"] != count(func(r map[string]any) bool { return r["status"] == "locked" }) || out["total"] == float64(0) {
		t.Errorf("status=locked: %v", out["total"])
	}
	for _, m := range items(t, out) {
		if m["status"] != "locked" {
			t.Errorf("not locked: %v", m["id"])
		}
	}
	_, out = list(t, e, "/v1/meetups?status=locked&status=settled&scope=all&limit=100", asAdmin...)
	if out["total"] != count(func(r map[string]any) bool { return r["status"] == "locked" || r["status"] == "settled" }) {
		t.Errorf("two statuses: %v", out["total"])
	}
	_, out = list(t, e, "/v1/meetups?date_from=2026-12-04&date_to=2026-12-30&scope=all&limit=100", asAdmin...)
	want := count(func(r map[string]any) bool { d := r["date"].(string); return d >= "2026-12-04" && d <= "2026-12-30" })
	if out["total"] != want || want < 3 {
		t.Errorf("date range includes both bounds: got %v, want %v", out["total"], want)
	}
	_, out = list(t, e, "/v1/menu_items?price_m_from=40000&price_m_to=45000&limit=100")
	for _, m := range items(t, out) {
		if p := m["price_m"].(float64); p < 40000 || p > 45000 {
			t.Errorf("price outside the range: %v", p)
		}
	}
	if len(items(t, out)) == 0 {
		t.Error("no item priced within the range")
	}
	_, all := list(t, e, "/v1/venues?limit=100")
	_, empty := list(t, e, "/v1/venues?kind=&q=&limit=100")
	if strings.Join(ids(items(t, empty)), ",") != strings.Join(ids(items(t, all)), ",") {
		t.Error("an empty value filtered something")
	}
	_, out = list(t, e, "/v1/meetups?sort=-date&scope=all&limit=2", asAdmin...)
	if rows := items(t, out); rows[0]["id"] != "m-15" {
		t.Errorf("sort=-date: %v", ids(rows))
	}
}

func TestSearchIgnoresCaseAndAccents(t *testing.T) {
	e := setup(t)
	for _, q := range []string{"ca phe muoi", "CÀ PHÊ MUỐI", "phe muoi"} {
		_, out := list(t, e, "/v1/menu_items?limit=100&q="+strings.ReplaceAll(q, " ", "%20"))
		if got := ids(items(t, out)); len(got) != 1 || got[0] != "mi-hx-3" {
			t.Errorf("q=%q: %v", q, got)
		}
	}
	_, out := list(t, e, "/v1/venues?q=hem%20xanh&search=name")
	if got := ids(items(t, out)); len(got) != 1 || got[0] != "v-hem-xanh" {
		t.Errorf("accents: %v", got)
	}
	_, out = list(t, e, "/v1/venues?q=binh%20thanh&search=name")
	if len(items(t, out)) != 0 {
		t.Error("search=name looked in another field")
	}
	_, out = list(t, e, "/v1/venues?q=binh%20thanh")
	if got := ids(items(t, out)); len(got) != 1 || got[0] != "v-hem-xanh" {
		t.Errorf("every text field: %v", got)
	}
	_, out = list(t, e, "/v1/menu_items?q=phin%20%C4%91en") // đ is d
	if got := ids(items(t, out)); len(got) != 1 || got[0] != "mi-nr-1" {
		t.Errorf("đ folds to d: %v", got)
	}
}

func TestBadQueriesAreRefusedAndNamed(t *testing.T) {
	e := setup(t)
	for target, field := range map[string]string{
		"/v1/venues?sort=nonsense":       "nonsense",
		"/v1/venues?colour=red":          "colour",
		"/v1/venues?pagee=2":             "pagee",
		"/v1/venues?colour_from=1":       "colour_from",
		"/v1/venues?limit=0":             "limit",
		"/v1/venues?page=x":              "page",
		"/v1/members?sort=email":         "email",
		"/v1/members?email=a@b.c":        "email",
		"/v1/members?q=a&search=email":   "email",
		"/v1/meetups?slots=2026":         "slots",
		"/v1/menu_items?price_m=cheap":   "price_m",
		"/v1/meetups?orders_locked=nope": "orders_locked",
	} {
		var who []string
		if strings.HasPrefix(target, "/v1/meetups") {
			who = asAdmin
		}
		code, out := list(t, e, target, who...)
		if code != http.StatusUnprocessableEntity || errorField(out) != field {
			t.Errorf("%s: %d, field %q", target, code, errorField(out))
		}
	}
}

func TestScopeAllIsAnAdminsRead(t *testing.T) {
	e := setup(t)
	organizer := []string{"X-Test-Role", "organizer", "X-Test-Member", "m-linh"}
	for _, name := range []string{"meetups", "responses", "orders", "payments"} {
		code, out := list(t, e, "/v1/"+name+"?scope=all", organizer...)
		if code != http.StatusForbidden || len(items(t, out)) != 0 {
			t.Errorf("%s: an Organizer's scope=all answered %d with %d records", name, code, len(items(t, out)))
		}
		if code, _ := list(t, e, "/v1/"+name+"?scope=all", asAdmin...); code != http.StatusOK {
			t.Errorf("%s: an Admin's scope=all answered %d", name, code)
		}
	}
}

func TestPrivateFieldsAreOmittedForEveryoneButAdminAndTheMember(t *testing.T) {
	e := setup(t)
	if code, _, _ := e.do(t, http.MethodPut, "/v1/members/m-an", map[string]any{"account_no": "123456", "bank_bin": "b-vcb"}, asAdmin...); code != http.StatusOK {
		t.Fatalf("admin edit: %d", code)
	}
	private := []string{"email", "bank_bin", "account_no", "account_name"}
	check := func(label string, rec map[string]any, want bool) {
		t.Helper()
		for _, k := range private[:3] {
			if _, has := rec[k]; has != want {
				t.Errorf("%s: %s present = %v, want %v", label, k, has, want)
			}
		}
	}
	_, one, _ := e.do(t, http.MethodGet, "/v1/members/m-an", nil)
	check("visitor, one", one, false)
	_, out := list(t, e, "/v1/members?limit=100")
	for _, m := range items(t, out) {
		check("visitor, list", m, false)
	}
	_, one, _ = e.do(t, http.MethodGet, "/v1/members/m-an", nil, "X-Test-Role", "organizer", "X-Test-Member", "m-linh")
	check("another member", one, false)
	_, one, _ = e.do(t, http.MethodGet, "/v1/members/m-an", nil, "X-Test-Role", "organizer", "X-Test-Member", "m-an")
	check("the member", one, true)
	_, one, _ = e.do(t, http.MethodGet, "/v1/members/m-an", nil, asAdmin...)
	check("admin", one, true)
	if one["name"] != "An Pham" {
		t.Errorf("public fields missing: %v", one)
	}
	if _, has := one["password_hash"]; has {
		t.Error("password_hash leaked")
	}
}

func TestWritesNeedTheOwnersSession(t *testing.T) {
	e := setup(t)
	venue := map[string]any{"name": "Quán thử", "area": "District 1", "kind": "coffee", "notes": ""}
	if code, _, _ := e.do(t, http.MethodPost, "/v1/venues", venue); code != http.StatusUnauthorized {
		t.Errorf("anonymous POST venue: %d", code)
	}
	if code, _, _ := e.do(t, http.MethodPost, "/v1/meetups", map[string]any{"name": "x"}); code != http.StatusUnauthorized {
		t.Errorf("anonymous POST meetup: %d", code)
	}
	if code, _, _ := e.do(t, http.MethodPost, "/v1/venues", venue, "X-Test-Role", "organizer", "X-Test-Member", "m-linh"); code != http.StatusForbidden {
		t.Errorf("organizer POST venue: %d", code)
	}
	for _, c := range [][2]string{{http.MethodPut, "/v1/venues/v-sen-tea"}, {http.MethodPut, "/v1/responses/r-14-an"}, {http.MethodPut, "/v1/orders/o-13-an"}, {http.MethodPut, "/v1/venues/nope"}} {
		if code, _, _ := e.do(t, c[0], c[1], map[string]any{"name": "Hack"}); code != http.StatusUnauthorized {
			t.Errorf("anonymous %s %s: %d", c[0], c[1], code)
		}
	}
	for _, p := range []string{"/v1/venues/v-sen-tea", "/v1/responses/r-14-an", "/v1/orders/o-13-an", "/v1/venues/nope"} {
		if code, _, _ := e.do(t, http.MethodDelete, p, nil); code != http.StatusUnauthorized {
			t.Errorf("anonymous DELETE %s: %d", p, code)
		}
	}
	_, got, _ := e.do(t, http.MethodGet, "/v1/venues/v-sen-tea", nil)
	if got["name"] != "Sen Tea House" {
		t.Errorf("record changed by a refused write: %v", got["name"])
	}
}

func TestTheOwnerAddsChangesAndDeletes(t *testing.T) {
	e := setup(t)
	code, created, hdr := e.do(t, http.MethodPost, "/v1/venues", map[string]any{"name": "Quán mới", "area": "", "kind": "tea", "notes": "", "updated_at": "1999-01-01T00:00:00+07:00", "id": "mine"}, asAdmin...)
	if code != http.StatusCreated {
		t.Fatalf("POST: %d %v", code, created)
	}
	id := created["id"].(string)
	if id == "" || id == "mine" || hdr.Get("Location") != "/v1/venues/"+id || created["created_at"] == nil || created["updated_at"] == "1999-01-01T00:00:00+07:00" {
		t.Errorf("created: %v, Location %q", created, hdr.Get("Location"))
	}
	_, out := list(t, e, "/v1/venues?limit=100")
	if rows := ids(items(t, out)); rows[len(rows)-1] != id || len(rows) != 5 {
		t.Errorf("a new record goes last: %v", rows)
	}
	before := created["updated_at"].(string)
	if code, _, _ := e.do(t, http.MethodPut, "/v1/venues/"+id, map[string]any{"name": "Quán đổi"}, asAdmin...); code != http.StatusOK {
		t.Fatalf("PUT: %d", code)
	}
	_, got, _ := e.do(t, http.MethodGet, "/v1/venues/"+id, nil)
	if got["name"] != "Quán đổi" || got["kind"] != "tea" || got["updated_at"].(string) < before {
		t.Errorf("after PUT: %v", got)
	}
	if code, _, _ := e.do(t, http.MethodPut, "/v1/venues/v-sen-tea", map[string]any{"notes": "edited"}, asAdmin...); code != http.StatusOK {
		t.Fatalf("PUT seeded: %d", code)
	}
	_, out = list(t, e, "/v1/venues?sort=-updated_at&limit=100")
	if rows := ids(items(t, out)); rows[0] != "v-sen-tea" {
		t.Errorf("sort=-updated_at: %v", rows)
	}
	if code, _, _ := e.do(t, http.MethodPut, "/v1/venues/nope", map[string]any{"name": "x"}, asAdmin...); code != http.StatusNotFound {
		t.Errorf("PUT unknown id is an upsert: %d", code)
	}
	if code, _, _ := e.do(t, http.MethodDelete, "/v1/venues/"+id, nil, asAdmin...); code != http.StatusNoContent {
		t.Errorf("DELETE: %d", code)
	}
	if code, _, _ := e.do(t, http.MethodGet, "/v1/venues/"+id, nil); code != http.StatusNotFound {
		t.Errorf("GET after DELETE: %d", code)
	}
	if code, _, _ := e.do(t, http.MethodDelete, "/v1/venues/"+id, nil, asAdmin...); code != http.StatusNotFound {
		t.Errorf("DELETE twice: %d", code)
	}
}

func TestWritesRefuseBadValuesAndNameTheField(t *testing.T) {
	e := setup(t)
	long := strings.Repeat("a", 81)
	cases := []struct {
		label, method, target string
		body                  map[string]any
		field, code           string
	}{
		{"long name on POST", http.MethodPost, "/v1/venues", map[string]any{"name": long}, "name", "TOO_LONG"},
		{"long name on PUT", http.MethodPut, "/v1/venues/v-sen-tea", map[string]any{"name": long}, "name", "TOO_LONG"},
		{"unknown field", http.MethodPost, "/v1/venues", map[string]any{"name": "x", "colour": "red"}, "colour", "UNKNOWN_FIELD"},
		{"missing name", http.MethodPost, "/v1/venues", map[string]any{"area": "x"}, "name", "REQUIRED"},
		{"bad option", http.MethodPost, "/v1/venues", map[string]any{"name": "x", "kind": "bar"}, "kind", "NOT_ALLOWED_VALUE"},
		{"missing ref", http.MethodPost, "/v1/menu_items", map[string]any{"venue": "nope", "name": "x", "price_m": 1}, "venue", "REF_NOT_FOUND"},
		{"negative price", http.MethodPost, "/v1/menu_items", map[string]any{"venue": "v-sen-tea", "name": "x", "price_m": -1}, "price_m", "OUT_OF_RANGE"},
		{"price as text", http.MethodPost, "/v1/menu_items", map[string]any{"venue": "v-sen-tea", "name": "x", "price_m": "cheap"}, "price_m", "INVALID_TYPE"},
		{"dropped price", http.MethodPost, "/v1/menu_items", map[string]any{"venue": "v-sen-tea", "name": "x"}, "price_m", "REQUIRED"},
		{"picture from a data url", http.MethodPut, "/v1/members/m-an", map[string]any{"avatar": "data:text/html,x"}, "avatar", "INVALID_FORMAT"},
		{"duplicate bank code", http.MethodPost, "/v1/banks", map[string]any{"name": "Other", "bin": "970436"}, "bin", "DUPLICATE"},
		{"duplicate email", http.MethodPost, "/v1/members", map[string]any{"name": "Dup", "email": "AN.PHAM@example.com"}, "email", "EMAIL_TAKEN"},
		{"id of another record", http.MethodPut, "/v1/venues/v-sen-tea", map[string]any{"id": "v-nha-rang"}, "id", "NOT_ALLOWED_VALUE"},
		{"not going with slots", http.MethodPut, "/v1/responses/r-14-duy", map[string]any{"free_slots": []string{"2026-12-30T15:00"}}, "free_slots", "NOT_ALLOWED_VALUE"},
		{"venue still in use", http.MethodDelete, "/v1/venues/v-hem-xanh", nil, "", "IN_USE"},
	}
	for _, c := range cases {
		status, out, _ := e.do(t, c.method, c.target, c.body, asAdmin...)
		errBody, _ := out["error"].(map[string]any)
		details, _ := errBody["details"].([]any)
		var gotCode string
		if len(details) > 0 {
			gotCode, _ = details[0].(map[string]any)["code"].(string)
		}
		wantStatus := http.StatusUnprocessableEntity
		switch c.code {
		case "DUPLICATE", "EMAIL_TAKEN", "IN_USE":
			wantStatus = http.StatusConflict
		}
		if status != wantStatus || errorField(out) != c.field || gotCode != c.code {
			t.Errorf("%s: status %d field %q code %q (%v)", c.label, status, errorField(out), gotCode, out)
		}
	}
	_, got, _ := e.do(t, http.MethodGet, "/v1/venues/v-sen-tea", nil)
	if got["name"] != "Sen Tea House" {
		t.Errorf("a refused write changed the record: %v", got["name"])
	}
	if code, _, _ := e.do(t, http.MethodPost, "/v1/venues", nil, "X-Test-Role", "admin", "X-Test-Member", "m-minh"); code != http.StatusBadRequest {
		t.Errorf("no Content-Type: %d", code)
	}
}

func TestMeetupsGetAnInviteCodeAndADayAndKeepInvited(t *testing.T) {
	e := setup(t)
	body := map[string]any{"name": "Cuộc hẹn mới", "organizer": "m-linh", "slots": []string{"2027-02-01T15:00"}, "invited": 4}
	code, created, _ := e.do(t, http.MethodPost, "/v1/meetups", body, asAdmin...)
	if code != http.StatusCreated || created["date"] != "2027-02-01" || len(created["invite_code"].(string)) != 12 || created["status"] != "surveying" || created["invited"] != float64(4) {
		t.Fatalf("meetup: %d %v", code, created)
	}
	if code, out, _ := e.do(t, http.MethodPost, "/v1/meetups", map[string]any{"name": "No day", "organizer": "m-linh"}, asAdmin...); code != http.StatusUnprocessableEntity || errorField(out) != "date" {
		t.Errorf("no slots and no date: %d %v", code, out)
	}
	_, before, _ := e.do(t, http.MethodGet, "/v1/meetups/m-14", nil, asAdmin...)
	guest := map[string]any{"meetup": "m-14", "name": "Khách", "rsvp": "going", "free_slots": []string{"2026-12-30T15:00"}}
	if code, _, _ := e.do(t, http.MethodPost, "/v1/responses", guest, asAdmin...); code != http.StatusCreated {
		t.Fatalf("admin-made response: %d", code)
	}
	_, after, _ := e.do(t, http.MethodGet, "/v1/meetups/m-14", nil, asAdmin...)
	if before["invited"] != float64(7) || after["invited"] != float64(7) {
		t.Errorf("invited changed: %v -> %v", before["invited"], after["invited"])
	}
}

func TestAVisitorAddsAnOrderOnTheServersTerms(t *testing.T) {
	e := setup(t)
	if code, _, _ := e.do(t, http.MethodPost, "/v1/responses", map[string]any{"meetup": "m-15", "name": "Khách"}); code != http.StatusUnauthorized {
		t.Errorf("a visitor posting to the generic responses route: %d", code)
	}
	order := map[string]any{"meetup": "m-14", "name": "Khách", "item": "mi-tc-1", "size": "L", "qty": 2, "amount": 1}
	code, created, _ := e.do(t, http.MethodPost, "/v1/orders", order)
	if code != http.StatusCreated || created["amount"] != float64(104000) || created["sugar"] != "50" {
		t.Errorf("order: %d %v", code, created)
	}
	for field, value := range map[string]any{"price": 1, "status": "paid"} {
		if code, out, _ := e.do(t, http.MethodPost, "/v1/orders", map[string]any{"meetup": "m-14", "name": "K", "item": "mi-tc-1", field: value}); code != http.StatusUnprocessableEntity || errorField(out) != field {
			t.Errorf("order with %s: %d %v", field, code, out)
		}
	}
	order["meetup"] = "m-13" // its orders are locked
	if code, out, _ := e.do(t, http.MethodPost, "/v1/orders", order); code != http.StatusConflict {
		t.Errorf("order on locked meetup: %d %v", code, out)
	}
	if code, _, _ := e.do(t, http.MethodPost, "/v1/orders", order, asAdmin...); code != http.StatusCreated {
		t.Errorf("the owner may still add to a locked meetup: %d", code)
	}
	_, edited, _ := e.do(t, http.MethodPut, "/v1/orders/"+created["id"].(string), map[string]any{"size": "M"}, asAdmin...)
	if edited["amount"] != float64(90000) {
		t.Errorf("changing the size does not re-price: %v", edited["amount"])
	}
	_, noted, _ := e.do(t, http.MethodPut, "/v1/menu_items/mi-tc-1", map[string]any{"price_m": 99000}, asAdmin...)
	_, again, _ := e.do(t, http.MethodPut, "/v1/orders/"+created["id"].(string), map[string]any{"note": "less sweet"}, asAdmin...)
	if noted["price_m"] != float64(99000) || again["amount"] != float64(90000) {
		t.Errorf("a note re-priced the order: %v", again["amount"])
	}
}

func TestPublicAddsAreLimitedForVisitorsOnly(t *testing.T) {
	e := setup(t)
	guest := map[string]any{"meetup": "m-14", "name": "Khách", "item": "mi-tc-1"}
	for i := 1; i <= 21; i++ {
		code, _, hdr := e.do(t, http.MethodPost, "/v1/orders", guest, "X-Forwarded-For", "203.0.113.9")
		switch {
		case i <= 20 && code != http.StatusCreated:
			t.Fatalf("request %d: %d", i, code)
		case i == 21 && (code != http.StatusTooManyRequests || hdr.Get("Retry-After") == ""):
			t.Fatalf("request 21: %d", code)
		}
	}
	for i := 0; i < 25; i++ {
		code, _, _ := e.do(t, http.MethodPost, "/v1/orders", guest, append([]string{"X-Forwarded-For", "203.0.113.9"}, asAdmin...)...)
		if code != http.StatusCreated {
			t.Fatalf("owner add %d: %d", i+1, code)
		}
	}
	member := []string{"X-Forwarded-For", "203.0.113.9", "X-Test-Role", "organizer", "X-Test-Member", "m-chi"}
	if code, _, _ := e.do(t, http.MethodPost, "/v1/orders", guest, member...); code != http.StatusCreated {
		t.Errorf("a member is limited as a visitor: %d", code)
	}
}

func TestUploads(t *testing.T) {
	e := setup(t)
	var img bytes.Buffer
	if err := png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	post := func(headers ...string) *httptest.ResponseRecorder {
		var form bytes.Buffer
		mw := multipart.NewWriter(&form)
		part, _ := mw.CreateFormFile("file", "x.png")
		_, _ = part.Write(img.Bytes())
		_ = mw.Close()
		req := httptest.NewRequest(http.MethodPost, "/v1/uploads", &form)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		for i := 0; i+1 < len(headers); i += 2 {
			req.Header.Set(headers[i], headers[i+1])
		}
		rec := httptest.NewRecorder()
		e.h.ServeHTTP(rec, req)
		return rec
	}
	if rec := post(); rec.Code != http.StatusUnauthorized {
		t.Errorf("anonymous upload: %d", rec.Code)
	}
	rec := post(asAdmin...)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload: %d %s", rec.Code, rec.Body.String())
	}
	var out map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || !strings.HasPrefix(out["url"], "/api/v1/files/") {
		t.Fatalf("answer: %s", rec.Body.String())
	}
	code, _, hdr := e.do(t, http.MethodGet, strings.TrimPrefix(out["url"], "/api"), nil)
	if code != http.StatusOK || hdr.Get("Content-Type") != "image/webp" {
		t.Errorf("the picture is not served as WebP: %d %q", code, hdr.Get("Content-Type"))
	}
	if code, _, _ := e.do(t, http.MethodPost, "/v1/uploads", map[string]any{"file": "x"}, asAdmin...); code != http.StatusUnprocessableEntity {
		t.Errorf("not a multipart form: %d", code)
	}
}

func TestAFailedQueryIs500AndAnUnreachableDatabaseIs503(t *testing.T) {
	e := setup(t)
	if _, err := e.pool.Exec(context.Background(), `ALTER TABLE meetups RENAME TO meetups_gone`); err != nil {
		t.Fatal(err)
	}
	code, out, _ := e.do(t, http.MethodGet, "/v1/meetups", nil, asAdmin...)
	body, _ := json.Marshal(out)
	if code != http.StatusInternalServerError || strings.Contains(string(body), "meetups") || out["error"].(map[string]any)["code"] != "INTERNAL" {
		t.Errorf("failed query: %d %s", code, body)
	}
	e.pool.Close()
	code, out, _ = e.do(t, http.MethodGet, "/v1/venues", nil)
	if code != http.StatusServiceUnavailable || out["error"].(map[string]any)["code"] != "UNAVAILABLE" {
		t.Errorf("closed pool: %d %v", code, out)
	}
}

func TestPaymentsKeepPaidAtInStepWithStatus(t *testing.T) {
	e := setup(t)
	if code, out, _ := e.do(t, http.MethodPut, "/v1/payments/p-13-chi", map[string]any{"status": "paid", "amount": 1}, asAdmin...); code != http.StatusOK || out["paid_at"] == nil || out["amount"] != float64(55000) {
		t.Errorf("mark paid: %d %v", code, out)
	}
	if code, out, _ := e.do(t, http.MethodPut, "/v1/payments/p-13-chi", map[string]any{"status": "unpaid"}, asAdmin...); code != http.StatusOK || out["paid_at"] != nil {
		t.Errorf("mark unpaid: %d %v", code, out)
	}
	code, out, _ := e.do(t, http.MethodPost, "/v1/payments", map[string]any{"meetup": "m-13", "name": "Extra", "status": "paid"}, asAdmin...)
	if code != http.StatusCreated || out["amount"] != float64(0) || out["paid_at"] == nil {
		t.Errorf("added payment: %d %v", code, out)
	}
}

func TestSortWorksOnAnyField(t *testing.T) {
	e := setup(t)
	_, out := list(t, e, "/v1/meetups?sort=status&scope=all&limit=100", asAdmin...)
	rows := items(t, out)
	journey := map[string]int{"surveying": 0, "locked": 1, "ordering": 2, "split": 3, "settled": 4}
	if !sort.SliceIsSorted(rows, func(i, j int) bool { return journey[rows[i]["status"].(string)] < journey[rows[j]["status"].(string)] }) {
		t.Errorf("sort=status follows the journey, not the alphabet: %v", rows)
	}
}

func TestPaymentsAreNeverAPublicList(t *testing.T) {
	e := setup(t)
	if code, out := list(t, e, "/v1/payments?limit=100"); code != http.StatusUnauthorized || len(items(t, out)) != 0 {
		t.Errorf("anonymous list: %d with %d records", code, len(items(t, out)))
	}
	if code, _, _ := e.do(t, http.MethodGet, "/v1/payments/p-13-linh", nil); code != http.StatusUnauthorized {
		t.Errorf("anonymous read of one: %d", code)
	}
	stranger := []string{"X-Test-Role", "member", "X-Test-Member", "m-nobody"}
	if code, out := list(t, e, "/v1/payments?limit=100", stranger...); code != http.StatusOK || len(items(t, out)) != 0 {
		t.Errorf("a stranger's list: %d with %d records", code, len(items(t, out)))
	}
	if code, _, _ := e.do(t, http.MethodGet, "/v1/payments/p-13-linh", nil, stranger...); code != http.StatusNotFound {
		t.Errorf("a stranger's read of one: %d", code)
	}
	payer := []string{"X-Test-Role", "member", "X-Test-Member", "m-an"}
	if code, out := list(t, e, "/v1/payments?limit=100", payer...); code != http.StatusOK || len(items(t, out)) != 1 {
		t.Errorf("a payer's list: %d with %d records, want their own one", code, len(items(t, out)))
	}
	organizer := []string{"X-Test-Role", "organizer", "X-Test-Member", "m-linh"}
	if code, out := list(t, e, "/v1/payments?limit=100", organizer...); code != http.StatusOK || len(items(t, out)) != 6 {
		t.Errorf("the organizer's list: %d with %d records, want all 6 of their meetup", code, len(items(t, out)))
	}
}

// The cafés, their menus and the banks are read only by signed-in pages: the
// guest's invite link has routes of its own. An address alone must not list them.
func TestReferenceListsNeedASession(t *testing.T) {
	e := setup(t)
	for _, name := range []string{"venues", "menu_items", "banks"} {
		if code, out := list(t, e, "/v1/"+name+"?limit=5", anonymous...); code != http.StatusUnauthorized || len(items(t, out)) != 0 {
			t.Errorf("anonymous list of %s: %d with %d records", name, code, len(items(t, out)))
		}
		if code, _, _ := e.do(t, http.MethodGet, "/v1/"+name+"/any-id", nil, anonymous...); code != http.StatusUnauthorized {
			t.Errorf("anonymous read of one %s: %d", name, code)
		}
		member := []string{"X-Test-Role", "member", "X-Test-Member", "m-an"}
		if code, _ := list(t, e, "/v1/"+name+"?limit=5", member...); code != http.StatusOK {
			t.Errorf("a member's list of %s: %d", name, code)
		}
	}
}
