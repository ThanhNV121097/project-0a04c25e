package billing

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/members"
	"github.com/ThanhNV121097/project-0a04c25e/backend/migrations"
)

const guestToken = "guest-token-for-gia"

const fixture = `
INSERT INTO banks (id, position, name, bin) VALUES ('b-vcb', 0, 'Vietcombank', '970436');
INSERT INTO members (id, position, name, email, joined, bank_bin, account_no, account_name, role) VALUES
 ('o', 0, 'Linh Organizer', 'o@x.vn', '2026-01-01', 'b-vcb', '0123456789', 'NGUYEN THI LINH', 'organizer'),
 ('a', 1, 'An', 'a@x.vn', '2026-01-01', NULL, NULL, NULL, 'organizer'),
 ('b', 2, 'Binh', 'b@x.vn', '2026-01-01', NULL, NULL, NULL, 'organizer'),
 ('s', 3, 'Stranger', 's@x.vn', '2026-01-01', NULL, NULL, NULL, 'organizer'),
 ('adm', 4, 'Admin', 'adm@x.vn', '2026-01-01', NULL, NULL, NULL, 'admin'),
 ('nb', 5, 'No Bank', 'nb@x.vn', '2026-01-01', NULL, NULL, NULL, 'organizer');
INSERT INTO venues (id, position, name) VALUES ('v1', 0, 'Cà phê Muối');
INSERT INTO menu_items (id, position, venue, name, price_m) VALUES ('i1', 0, 'v1', 'Muối', 50000);
INSERT INTO meetups (id, position, name, status, organizer, venue, date, invite_code) VALUES
 ('m1', 0, 'Friday coffee', 'ordering', 'o', 'v1', '2026-12-30', 'code1'),
 ('m2', 1, 'Early', 'surveying', 'o', NULL, '2026-12-31', 'code2'),
 ('m3', 2, 'Nobody ordered', 'ordering', 'o', 'v1', '2026-12-31', 'code3');
INSERT INTO responses (id, position, meetup, member, name, token_hash) VALUES
 ('r-a', 0, 'm1', 'a', 'An', NULL),
 ('r-g', 1, 'm1', NULL, 'Guest Gia', NULL);
INSERT INTO orders (id, position, meetup, member, response, name, item, amount) VALUES
 ('l1', 0, 'm1', 'a', NULL, 'An', 'i1', 100000),
 ('l2', 1, 'm1', 'b', NULL, 'Binh', 'i1', 50000),
 ('l3', 2, 'm1', NULL, 'r-g', 'Guest Gia', 'i1', 50000);
`

type env struct {
	pool *pgxpool.Pool
	h    http.Handler
	svc  *Service
}

func newEnv(t *testing.T) env {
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
	schema := "billing_" + hex.EncodeToString(b[:])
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
	for _, name := range []string{"20261228000200_create_site_tables.up.sql", "20261228000500_payments_meetup_index.up.sql"} {
		ddl, err := fs.ReadFile(migrations.Files, name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(ddl)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	sum := sha256.Sum256([]byte(guestToken))
	if _, err := pool.Exec(ctx, fixture); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE responses SET token_hash = $1 WHERE id = 'r-g'`, hex.EncodeToString(sum[:])); err != nil {
		t.Fatal(err)
	}
	identify := func(r *http.Request) (Caller, error) {
		id := r.Header.Get("X-Test-Member")
		if id == "" {
			return Caller{}, nil
		}
		role := "organizer"
		if id == "adm" {
			role = "admin"
		}
		return Caller{MemberID: id, Role: role}, nil
	}
	svc := New(pool, identify, members.New(pool).BankOf)
	mux := http.NewServeMux()
	svc.Register(mux)
	return env{pool: pool, h: apikit.RequestID(apikit.PathGuard(mux)), svc: svc}
}

func (e env) do(t *testing.T, method, path, body string, headers ...string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	var out map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s %s: %v: %s", method, path, err, rec.Body)
		}
	}
	return rec.Code, out
}

func as(id string) []string { return []string{"X-Test-Member", id} }

func errCode(out map[string]any) string {
	e, _ := out["error"].(map[string]any)
	c, _ := e["code"].(string)
	return c
}

func detailCodes(out map[string]any) []string {
	e, _ := out["error"].(map[string]any)
	ds, _ := e["details"].([]any)
	var codes []string
	for _, d := range ds {
		m := d.(map[string]any)
		codes = append(codes, m["code"].(string))
	}
	return codes
}

func rowOf(t *testing.T, out map[string]any, key string) map[string]any {
	t.Helper()
	list, _ := out["people"].([]any)
	for _, p := range list {
		if m := p.(map[string]any); m["person_key"] == key {
			return m
		}
	}
	t.Fatalf("no %s in %v", key, out["people"])
	return nil
}

const byOrder = `{"bill_total":200000,"bill_shipping":0,"bill_discount":0,"bill_tip":0,"split_mode":"by_order","paid_by":"o"}`

func (e env) save(t *testing.T, body, who string) (int, map[string]any) {
	t.Helper()
	return e.do(t, http.MethodPut, "/v1/meetups/m1/bill", body, as(who)...)
}

func TestSaveStoresTheServersSharesAndMarksThePayer(t *testing.T) {
	e := newEnv(t)
	code, out := e.save(t, byOrder, "o")
	if code != http.StatusOK || out["stage"] != "split" || out["is_saved"] != true || out["grand_total"] != 200000.0 {
		t.Fatalf("save: %d %v", code, out)
	}
	if out["people_total"] != 4.0 || out["people_paid"] != 1.0 || out["paid_so_far"] != 0.0 || out["still_to_collect"] != 200000.0 {
		t.Fatalf("figures: %v", out)
	}
	for key, want := range map[string]float64{"member:a": 100000, "member:b": 50000, "response:r-g": 50000, "member:o": 0} {
		if got := rowOf(t, out, key); got["share"] != want {
			t.Fatalf("%s pays %v, want %v", key, got["share"], want)
		}
	}
	if payer := rowOf(t, out, "member:o"); payer["status"] != "paid" || payer["paid_at"] == nil || payer["is_payer"] != true {
		t.Fatalf("the payer's row: %v", payer)
	}
	if an := rowOf(t, out, "member:a"); an["status"] != "unpaid" || an["paid_at"] != nil {
		t.Fatalf("a debtor's row: %v", an)
	}
	if !strings.HasSuffix(rowOf(t, out, "member:o")["paid_at"].(string), "+07:00") {
		t.Fatalf("paid_at is not Vietnam time: %v", rowOf(t, out, "member:o")["paid_at"])
	}
	// The client's own shares are discarded outside custom mode.
	withShares := strings.Replace(byOrder, `"paid_by":"o"`, `"paid_by":"o","shares":[{"person_key":"member:a","amount":1}]`, 1)
	if code, out := e.save(t, withShares, "o"); code != http.StatusOK || rowOf(t, out, "member:a")["share"] != 100000.0 {
		t.Fatalf("client shares were stored: %d %v", code, out)
	}
	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM payments WHERE meetup = 'm1'`).Scan(&n); err != nil || n != 4 {
		t.Fatalf("payment rows after saving twice: %d %v", n, err)
	}
}

func TestMarkingPaidSettlesAndUnmarkingReopens(t *testing.T) {
	e := newEnv(t)
	_, saved := e.save(t, byOrder, "o")
	ids := map[string]string{}
	for _, key := range []string{"member:a", "member:b", "response:r-g", "member:o"} {
		ids[key] = rowOf(t, saved, key)["payment"].(string)
	}
	patch := func(id, status, who string) (int, map[string]any) {
		return e.do(t, http.MethodPatch, "/v1/payments/"+id, `{"status":"`+status+`"}`, as(who)...)
	}
	if code, out := patch(ids["member:a"], "paid", "a"); code != http.StatusForbidden || errCode(out) != "PERMISSION_DENIED" {
		t.Fatalf("a debtor marked their own row: %d %v", code, out)
	}
	if code, out := patch(ids["member:a"], "paid", "s"); code != http.StatusNotFound {
		t.Fatalf("a stranger: %d %v", code, out)
	}
	if code, out := patch(ids["member:o"], "unpaid", "o"); code != http.StatusConflict || detailCodes(out)[0] != "IS_PAYER" {
		t.Fatalf("the payer's row: %d %v", code, out)
	}
	if code, out := patch(ids["member:a"], "maybe", "o"); code != http.StatusUnprocessableEntity || detailCodes(out)[0] != "NOT_ALLOWED_VALUE" {
		t.Fatalf("a bad status: %d %v", code, out)
	}
	code, first := patch(ids["member:a"], "paid", "o")
	if code != http.StatusOK || first["status"] != "paid" || first["paid_at"] == nil {
		t.Fatalf("mark: %d %v", code, first)
	}
	_, again := patch(ids["member:a"], "paid", "o")
	if again["paid_at"] != first["paid_at"] {
		t.Fatalf("marking twice moved the time: %v then %v", first["paid_at"], again["paid_at"])
	}
	patch(ids["member:b"], "paid", "adm")
	_, out := e.do(t, http.MethodGet, "/v1/meetups/m1/bill", "", as("o")...)
	if out["stage"] != "split" || out["people_paid"] != 3.0 {
		t.Fatalf("three of four: %v", out)
	}
	patch(ids["response:r-g"], "paid", "o")
	_, out = e.do(t, http.MethodGet, "/v1/meetups/m1/bill", "", as("o")...)
	if out["stage"] != "settled" || out["people_paid"] != 4.0 || out["still_to_collect"] != 0.0 {
		t.Fatalf("settled: %v", out)
	}
	if code, un := patch(ids["member:b"], "unpaid", "o"); code != http.StatusOK || un["paid_at"] != nil {
		t.Fatalf("unmark: %d %v", code, un)
	}
	_, out = e.do(t, http.MethodGet, "/v1/meetups/m1/bill", "", as("o")...)
	if out["stage"] != "split" || out["people_paid"] != 3.0 {
		t.Fatalf("reopened: %v", out)
	}
}

func TestChangingAPaidShareNeedsConfirmation(t *testing.T) {
	e := newEnv(t)
	_, saved := e.save(t, byOrder, "o")
	e.do(t, http.MethodPatch, "/v1/payments/"+rowOf(t, saved, "member:a")["payment"].(string), `{"status":"paid"}`, as("o")...)
	_, before := e.do(t, http.MethodGet, "/v1/meetups/m1/bill", "", as("o")...)

	changed := strings.Replace(byOrder, `"bill_total":200000`, `"bill_total":400000`, 1)
	code, out := e.save(t, changed, "o")
	if code != http.StatusConflict || errCode(out) != "CONFLICT" || len(detailCodes(out)) != 1 || detailCodes(out)[0] != "PAID_SHARES_WOULD_CHANGE" {
		t.Fatalf("unconfirmed: %d %v", code, out)
	}
	_, same := e.do(t, http.MethodGet, "/v1/meetups/m1/bill", "", as("o")...)
	if same["grand_total"] != 200000.0 || rowOf(t, same, "member:a")["share"] != 100000.0 {
		t.Fatalf("a refused save changed something: %v", same)
	}
	confirmed := strings.Replace(changed, `"paid_by":"o"`, `"paid_by":"o","confirm_paid_changes":true`, 1)
	code, out = e.save(t, confirmed, "o")
	if code != http.StatusOK || rowOf(t, out, "member:a")["share"] != 200000.0 {
		t.Fatalf("confirmed: %d %v", code, out)
	}
	if an, was := rowOf(t, out, "member:a"), rowOf(t, before, "member:a"); an["status"] != "paid" || an["paid_at"] != was["paid_at"] {
		t.Fatalf("the paid mark or its time moved: %v vs %v", an, was)
	}
	// A new payer needs the same confirmation: the old payer's row stops being paid.
	moved := strings.Replace(byOrder, `"paid_by":"o"`, `"paid_by":"b"`, 1)
	if code, out := e.save(t, strings.Replace(moved, "200000", "400000", 1), "o"); code != http.StatusConflict {
		t.Fatalf("a new payer: %d %v", code, out)
	}
}

func TestOnlyTheOrganizerWritesAndTheBodyIsStrict(t *testing.T) {
	e := newEnv(t)
	if code, out := e.do(t, http.MethodPut, "/v1/meetups/m1/bill", byOrder); code != http.StatusUnauthorized || errCode(out) != "UNAUTHENTICATED" {
		t.Fatalf("no session: %d %v", code, out)
	}
	if code, out := e.save(t, byOrder, "a"); code != http.StatusForbidden || errCode(out) != "PERMISSION_DENIED" {
		t.Fatalf("a participant: %d %v", code, out)
	}
	if code, _ := e.save(t, byOrder, "s"); code != http.StatusNotFound {
		t.Fatalf("a stranger: %d", code)
	}
	if code, out := e.do(t, http.MethodPut, "/v1/meetups/m1/bill", byOrder, "X-Guest-Token", guestToken); code != http.StatusForbidden {
		t.Fatalf("a personal link: %d %v", code, out)
	}
	if code, out := e.save(t, strings.Replace(byOrder, `"paid_by"`, `"stray":1,"paid_by"`, 1), "o"); code != http.StatusBadRequest || errCode(out) != "MALFORMED_REQUEST" || detailCodes(out)[0] != "UNKNOWN_FIELD" {
		t.Fatalf("an unknown field: %d %v", code, out)
	}
	if code, out := e.save(t, strings.Replace(byOrder, "200000", "1.5", 1), "o"); code != http.StatusBadRequest || detailCodes(out)[0] != "INVALID_TYPE" {
		t.Fatalf("a fraction: %d %v", code, out)
	} else if field := out["error"].(map[string]any)["details"].([]any)[0].(map[string]any)["field"]; field != "bill_total" {
		t.Fatalf("the wrong-typed field is named %v, not bill_total", field)
	}
	for body, want := range map[string]string{
		`{"bill_total":0,"bill_shipping":0,"bill_discount":0,"bill_tip":0,"split_mode":"by_order","paid_by":"o"}`:       "OUT_OF_RANGE",
		`{"bill_total":-1,"bill_shipping":0,"bill_discount":0,"bill_tip":0,"split_mode":"by_order","paid_by":"o"}`:      "OUT_OF_RANGE",
		`{"bill_total":1000000000001,"bill_shipping":0,"bill_discount":0,"bill_tip":0,"split_mode":"equal","paid_by":"o"}`: "OUT_OF_RANGE",
		`{"bill_shipping":0,"bill_discount":0,"bill_tip":0,"split_mode":"by_order","paid_by":"o"}`:                      "REQUIRED",
		`{"bill_total":5,"bill_shipping":0,"bill_discount":0,"bill_tip":0,"split_mode":"half","paid_by":"o"}`:           "NOT_ALLOWED_VALUE",
		`{"bill_total":5000,"bill_shipping":0,"bill_discount":0,"bill_tip":0,"split_mode":"equal","paid_by":"nobody"}`:   "REF_NOT_FOUND",
	} {
		if code, out := e.save(t, body, "o"); code != http.StatusUnprocessableEntity || detailCodes(out)[0] != want {
			t.Fatalf("%s: %d %v (want %s)", body, code, out, want)
		}
	}
	if code, out := e.do(t, http.MethodPut, "/v1/meetups/m2/bill", byOrder, as("o")...); code != http.StatusConflict || detailCodes(out)[0] != "STAGE_NOT_ALLOWED" {
		t.Fatalf("a meetup still in the survey: %d %v", code, out)
	}
	if code, out := e.do(t, http.MethodPut, "/v1/meetups/m3/bill", strings.Replace(byOrder, "by_order", "equal", 1), as("o")...); code != http.StatusConflict || detailCodes(out)[0] != "STAGE_NOT_ALLOWED" {
		t.Fatalf("nobody ordered: %d %v", code, out)
	}
	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM payments`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("a refused save left %d rows (%v)", n, err)
	}
}

func TestCustomModeAndThePreview(t *testing.T) {
	e := newEnv(t)
	preview := func(body string) (int, map[string]any) {
		return e.do(t, http.MethodPost, "/v1/meetups/m1/split-previews", body, as("o")...)
	}
	custom := func(a, b, g, o int) string {
		return `{"bill_total":200000,"bill_shipping":0,"bill_discount":0,"bill_tip":0,"split_mode":"custom","paid_by":"o","shares":[` +
			`{"person_key":"member:a","amount":` + itoa(a) + `},{"person_key":"member:b","amount":` + itoa(b) + `},` +
			`{"person_key":"response:r-g","amount":` + itoa(g) + `},{"person_key":"member:o","amount":` + itoa(o) + `}]}`
	}
	code, out := preview(custom(100000, 50000, 20000, 0))
	if code != http.StatusOK || out["unassigned"] != 30000.0 || out["assigned"] != 170000.0 {
		t.Fatalf("an incomplete custom split is a figure, not an error: %d %v", code, out)
	}
	if code, out := e.save(t, custom(100000, 50000, 20000, 0), "o"); code != http.StatusUnprocessableEntity || detailCodes(out)[0] != "SHARES_MISMATCH" {
		t.Fatalf("saving a short split: %d %v", code, out)
	}
	if code, out := preview(`{"bill_total":200000,"bill_shipping":0,"bill_discount":0,"bill_tip":0,"split_mode":"custom","paid_by":"o","shares":[{"person_key":"member:zz","amount":1}]}`); code != http.StatusUnprocessableEntity || detailCodes(out)[0] != "SHARES_MISMATCH" {
		t.Fatalf("a stranger: %d %v", code, out)
	}
	if code, out := preview(`{"bill_total":200000,"bill_shipping":0,"bill_discount":0,"bill_tip":0,"split_mode":"custom","paid_by":"o","shares":[{"person_key":"member:a","amount":1},{"person_key":"member:a","amount":2}]}`); code != http.StatusUnprocessableEntity || detailCodes(out)[0] != "DUPLICATE" {
		t.Fatalf("a duplicate: %d %v", code, out)
	}
	if code, out := e.do(t, http.MethodPost, "/v1/meetups/m1/split-previews", custom(1, 1, 1, 1), as("a")...); code != http.StatusForbidden {
		t.Fatalf("a participant's preview: %d %v", code, out)
	}
	code, out = e.save(t, custom(90123, 60000, 49877, 0), "o")
	if code != http.StatusOK || rowOf(t, out, "member:a")["share"] != 90123.0 {
		t.Fatalf("a complete custom split: %d %v", code, out)
	}
	// A preview of an unsaved split writes nothing.
	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM payments WHERE meetup = 'm1'`).Scan(&n); err != nil || n != 4 {
		t.Fatalf("rows %d %v", n, err)
	}
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func TestWhoMayReadTheBillAndTheQR(t *testing.T) {
	e := newEnv(t)
	code, before := e.do(t, http.MethodGet, "/v1/meetups/m1/bill", "", as("o")...)
	if code != http.StatusOK || before["is_saved"] != false || before["paid_by"] != nil || before["has_orders"] != true || before["stage"] != "ordering" {
		t.Fatalf("an unsaved bill: %d %v", code, before)
	}
	if payer := before["payer"].(map[string]any); payer["member"] != "o" || payer["has_bank"] != true {
		t.Fatalf("the default payer: %v", payer)
	}
	if got := rowOf(t, before, "member:a"); got["payment"] != nil || got["share"] != 0.0 {
		t.Fatalf("an unsaved zero bill: %v", got)
	}
	_, saved := e.save(t, byOrder, "o")
	idA := rowOf(t, saved, "member:a")["payment"].(string)
	idG := rowOf(t, saved, "response:r-g")["payment"].(string)
	idO := rowOf(t, saved, "member:o")["payment"].(string)

	if code, _ := e.do(t, http.MethodGet, "/v1/meetups/m1/bill", ""); code != http.StatusUnauthorized {
		t.Fatalf("no session: %d", code)
	}
	if code, _ := e.do(t, http.MethodGet, "/v1/meetups/m1/bill", "", as("s")...); code != http.StatusNotFound {
		t.Fatalf("a stranger: %d", code)
	}
	if code, _ := e.do(t, http.MethodGet, "/v1/meetups/nope/bill", "", as("o")...); code != http.StatusNotFound {
		t.Fatalf("an unknown meetup: %d", code)
	}
	code, mine := e.do(t, http.MethodGet, "/v1/meetups/m1/bill", "", as("b")...)
	if people := mine["people"].([]any); code != http.StatusOK || len(people) != 1 || mine["people_total"] != 4.0 || mine["grand_total"] != 200000.0 {
		t.Fatalf("a debtor sees their row and every figure: %d %v", code, mine)
	}
	if raw, _ := json.Marshal(mine); strings.Contains(string(raw), "0123456789") || strings.Contains(string(raw), "account") {
		t.Fatalf("the payer's bank leaked: %s", raw)
	}

	code, qr := e.do(t, http.MethodGet, "/v1/payments/"+idA+"/qr", "", as("a")...)
	if code != http.StatusOK || qr["amount"] != 100000.0 || qr["has_bank"] != true || qr["caption"] != "NGUYEN THI LINH, Vietcombank" || qr["memo"] != "Friday coffee An" {
		t.Fatalf("a debtor's own QR: %d %v", code, qr)
	}
	if img, _ := qr["image"].(string); !strings.HasPrefix(img, "data:image/png;base64,") {
		t.Fatalf("image: %.40v", qr["image"])
	}
	if raw, _ := json.Marshal(qr); strings.Contains(string(raw), "0123456789") || strings.Contains(string(raw), "970436") {
		t.Fatalf("the QR answer carries the account as text: %s", raw)
	}
	if code, out := e.do(t, http.MethodGet, "/v1/payments/"+idA+"/qr", "", as("b")...); code != http.StatusForbidden || errCode(out) != "PERMISSION_DENIED" {
		t.Fatalf("another debtor's QR: %d %v", code, out)
	}
	if code, _ := e.do(t, http.MethodGet, "/v1/payments/"+idA+"/qr", "", as("s")...); code != http.StatusNotFound {
		t.Fatalf("a stranger's QR: %d", code)
	}
	if code, _ := e.do(t, http.MethodGet, "/v1/payments/"+idA+"/qr", "", as("o")...); code != http.StatusOK {
		t.Fatalf("the organizer's QR: %d", code)
	}
	if code, _ := e.do(t, http.MethodGet, "/v1/payments/"+idA+"/qr", ""); code != http.StatusUnauthorized {
		t.Fatalf("no identity: %d", code)
	}
	if code, out := e.do(t, http.MethodGet, "/v1/payments/"+idO+"/qr", "", as("o")...); code != http.StatusConflict || detailCodes(out)[0] != "IS_PAYER" {
		t.Fatalf("the payer owes nothing: %d %v", code, out)
	}
	if code, out := e.do(t, http.MethodGet, "/v1/payments/"+idG+"/qr", "", "X-Guest-Token", guestToken); code != http.StatusOK || out["amount"] != 50000.0 {
		t.Fatalf("a guest's own QR: %d %v", code, out)
	}
	if code, _ := e.do(t, http.MethodGet, "/v1/payments/"+idA+"/qr", "", "X-Guest-Token", guestToken); code != http.StatusForbidden {
		t.Fatalf("a guest on another's share: %d", code)
	}
	if code, _ := e.do(t, http.MethodGet, "/v1/payments/"+idG+"/qr", "", "X-Guest-Token", "not-a-token"); code != http.StatusUnauthorized {
		t.Fatalf("an unknown token: %d", code)
	}

	// The amount follows the saved share; a payer with no bank gets no code.
	e.save(t, strings.Replace(byOrder, "200000", "400000", 1), "o")
	if _, qr := e.do(t, http.MethodGet, "/v1/payments/"+idA+"/qr", "", as("a")...); qr["amount"] != 200000.0 {
		t.Fatalf("after a re-save: %v", qr)
	}
	if _, err := e.pool.Exec(context.Background(), `UPDATE members SET account_no = NULL WHERE id = 'o'`); err != nil {
		t.Fatal(err)
	}
	if code, qr := e.do(t, http.MethodGet, "/v1/payments/"+idA+"/qr", "", as("a")...); code != http.StatusOK || qr["has_bank"] != false || qr["image"] != nil || qr["caption"] != nil {
		t.Fatalf("no bank: %d %v", code, qr)
	}
}

func TestMePaymentForTheInvitePage(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if mine, err := e.svc.MePayment(ctx, "m1", "r-g", ""); err != nil || mine != nil {
		t.Fatalf("before a split: %v %v", mine, err)
	}
	e.save(t, byOrder, "o")
	mine, err := e.svc.MePayment(ctx, "m1", "r-g", "")
	if err != nil || mine == nil || mine.Amount != 50000 || mine.Status != "unpaid" || mine.PayerName != "Linh Organizer" || !mine.HasBank {
		t.Fatalf("a guest's share: %+v %v", mine, err)
	}
	if mine, err := e.svc.MePayment(ctx, "m1", "", "a"); err != nil || mine == nil || mine.Amount != 100000 {
		t.Fatalf("a member's share: %+v %v", mine, err)
	}
	if mine, err := e.svc.MePayment(ctx, "m1", "r-other", ""); err != nil || mine != nil {
		t.Fatalf("somebody else: %+v %v", mine, err)
	}
}

func TestAFailedQueryIs500AndLeaksNothing(t *testing.T) {
	e := newEnv(t)
	if _, err := e.pool.Exec(context.Background(), `ALTER TABLE payments RENAME TO payments_away`); err != nil {
		t.Fatal(err)
	}
	code, out := e.save(t, byOrder, "o")
	if code != http.StatusInternalServerError || errCode(out) != "INTERNAL" {
		t.Fatalf("%d %v", code, out)
	}
	if raw, _ := json.Marshal(out); strings.Contains(string(raw), "payments") {
		t.Fatalf("the answer names a table: %s", raw)
	}
	var stage string
	if err := e.pool.QueryRow(context.Background(), `SELECT status FROM meetups WHERE id = 'm1'`).Scan(&stage); err != nil || stage != "ordering" {
		t.Fatalf("a failed save left the meetup %q (%v)", stage, err)
	}
}

func TestPayerWhoOrderedNothingStillHasARow(t *testing.T) {
	e := newEnv(t)
	body := strings.Replace(byOrder, `"split_mode":"by_order"`, `"split_mode":"equal"`, 1)
	body = strings.Replace(body, `"bill_total":200000`, `"bill_total":100500`, 1)
	code, out := e.save(t, body, "o")
	if code != http.StatusOK {
		t.Fatalf("%d %v", code, out)
	}
	if payer := rowOf(t, out, "member:o"); payer["share"] != 25500.0 {
		t.Fatalf("the payer takes the rounding: %v", payer)
	}
	var sum float64
	for _, p := range out["people"].([]any) {
		sum += p.(map[string]any)["share"].(float64)
	}
	if sum != 100500 {
		t.Fatalf("shares add up to %v", sum)
	}
}
