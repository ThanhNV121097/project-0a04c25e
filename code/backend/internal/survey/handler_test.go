package survey

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/migrations"
)

// testPool makes a schema of this test's own, applies the site tables' real
// migration there and answers a pool whose search_path is that schema.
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
	schema := "survey_" + hex.EncodeToString(b[:])
	ddl := func(verb string) string {
		var out string
		if err := admin.QueryRow(ctx, `SELECT format($1::text, $2::text)`, verb, schema).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	if _, err := admin.Exec(ctx, ddl("CREATE SCHEMA %I")); err != nil {
		t.Fatal(err)
	}
	drop := ddl("DROP SCHEMA IF EXISTS %I CASCADE")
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

const fixtures = `
INSERT INTO members (id, position, name, email, role) VALUES
  ('m-org', 0, 'Organizer', 'org@example.com', 'organizer'),
  ('m-orgb', 1, 'Organizer B', 'orgb@example.com', 'organizer'),
  ('m-stranger', 2, 'Stranger', 'stranger@example.com', 'organizer'),
  ('m-admin', 3, 'Admin', 'admin@example.com', 'admin');
INSERT INTO venues (id, position, name, area) VALUES
  ('v-hem-xanh', 0, 'Hẽm Xanh Coffee', 'Bình Thạnh'),
  ('v-tra-chieu', 1, 'Trà Chiều 27', 'District 3'),
  ('v-nha-rang', 2, 'Nhà Rang', 'District 1');
INSERT INTO meetups (id, position, name, status, organizer, venue_options, slots, date, invite_code, invited) VALUES
  ('m-vote', 0, 'Survey fixture', 'surveying', 'm-org', '{v-hem-xanh,v-tra-chieu}',
   '{2026-12-31T10:00,2026-12-30T15:00,2026-12-31T19:00,2027-01-01T00:30}', '2026-12-30', 'vote-1', 6),
  ('m-open', 1, 'Any café', 'surveying', 'm-org', '{}', '{2026-12-30T15:00}', '2026-12-30', 'open-1', 0);
INSERT INTO responses (id, position, meetup, member, name, rsvp, free_slots, area, budget, favourites, allergies, reminder_contact) VALUES
  ('r-tuan', 0, 'm-vote', NULL, 'Tuan', 'going', '{2026-12-30T15:00,2026-12-31T10:00}', 'District 3', 40000, 'Cà phê muối', 'peanuts', 'tuan@example.com'),
  ('r-an', 1, 'm-vote', NULL, 'An', 'going', '{2026-12-30T15:00}', 'District 3', 50000, 'Trà đào', '', NULL),
  ('r-binh', 2, 'm-vote', NULL, 'Binh', 'going', '{2026-12-30T15:00}', 'Bình Thạnh', 60000, '', '', NULL),
  ('r-chi', 3, 'm-vote', NULL, 'Chi', 'not_going', '{}', '', NULL, '', '', NULL),
  ('r-orgb', 4, 'm-vote', 'm-orgb', 'Organizer B', 'going', '{}', '', NULL, '', '', NULL);
`

func serve(pool *pgxpool.Pool) http.Handler {
	svc := New(pool, func(r *http.Request) (Identity, error) {
		return Identity{MemberID: r.Header.Get("X-Test-Member"), Role: r.Header.Get("X-Test-Role")}, nil
	})
	mux := http.NewServeMux()
	svc.Register(mux)
	return apikit.RequestID(apikit.PathGuard(mux))
}

func seeded(t *testing.T) (*pgxpool.Pool, http.Handler) {
	t.Helper()
	pool := testPool(t)
	if _, err := pool.Exec(context.Background(), fixtures); err != nil {
		t.Fatal(err)
	}
	return pool, serve(pool)
}

var (
	asOrg      = []string{"X-Test-Member", "m-org", "X-Test-Role", "organizer"}
	asOrgB     = []string{"X-Test-Member", "m-orgb", "X-Test-Role", "organizer"}
	asStranger = []string{"X-Test-Member", "m-stranger", "X-Test-Role", "organizer"}
	asAdmin    = []string{"X-Test-Member", "m-admin", "X-Test-Role", "admin"}
)

func do(h http.Handler, method, path, body string, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

type problem struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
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
		t.Fatalf("not an error envelope: %s", rec.Body)
	}
	return p
}

func expect(t *testing.T, rec *httptest.ResponseRecorder, status int, code, detail string) {
	t.Helper()
	p := problemOf(t, rec)
	got := ""
	if len(p.Error.Details) > 0 {
		got = p.Error.Details[0].Code
	}
	if rec.Code != status || p.Error.Code != code || got != detail {
		t.Fatalf("want %d %s %q, got %d %s %q: %s", status, code, detail, rec.Code, p.Error.Code, got, rec.Body)
	}
}

func TestResultsEqualTheStoredAnswers(t *testing.T) {
	_, h := seeded(t)
	rec := do(h, http.MethodGet, "/v1/meetups/m-vote/survey-results", "", asOrg...)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("content type %q", ct)
	}
	if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get(apikit.RequestIDHeader) == "" {
		t.Fatalf("headers %v", rec.Header())
	}
	for _, leak := range []string{"reminder", "token", "tuan@example.com", "m-orgb"} {
		if strings.Contains(rec.Body.String(), leak) {
			t.Fatalf("the aggregate leaks %q: %s", leak, rec.Body)
		}
	}
	var got Results
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	// The five answers include the Organizer B member answer (going, no slots).
	if got.MeetupID != "m-vote" || got.InvitedN != 6 || got.Responses != 5 || got.Going != 4 || got.NotGoing != 1 {
		t.Fatalf("counts: %+v", got)
	}
	if len(got.Slots) != 4 || got.Slots[0].Slot != "2026-12-31T10:00" || got.Slots[0].Free != 1 || got.Slots[0].People != 4 {
		t.Fatalf("slots keep the stored order: %+v", got.Slots)
	}
	if best := got.Slots[1]; best.Slot != "2026-12-30T15:00" || best.Free != 3 || !best.IsBestFit || strings.Join(best.Names, ",") != "Tuan,An,Binh" {
		t.Fatalf("best fit: %+v", best)
	}
	if got.EasiestArea == nil || got.EasiestArea.Area != "District 3" || got.EasiestArea.Count != 2 {
		t.Fatalf("easiest area: %+v", got.EasiestArea)
	}
	if b := got.Budget; *b.Min != 40000 || *b.Max != 60000 || *b.Median != 50000 {
		t.Fatalf("budget: %+v", b)
	}
	if p := got.Preferences[0]; p.Name != "Tuan" || p.Favourites != "Cà phê muối" || p.Allergies != "peanuts" {
		t.Fatalf("preferences: %+v", got.Preferences)
	}
}

func TestResultsOfAMeetupWithNoAnswers(t *testing.T) {
	_, h := seeded(t)
	rec := do(h, http.MethodGet, "/v1/meetups/m-open/survey-results", "", asOrg...)
	var got Results
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("%d %v %s", rec.Code, err, rec.Body)
	}
	if got.Responses != 0 || got.InvitedN != 0 || got.EasiestArea != nil || got.Budget.Min != nil || len(got.Slots) != 1 || got.Slots[0].Free != 0 || got.Slots[0].IsBestFit {
		t.Fatalf("%+v", got)
	}
}

func TestResultsPermissions(t *testing.T) {
	_, h := seeded(t)
	path := "/v1/meetups/m-vote/survey-results"
	expect(t, do(h, http.MethodGet, path, ""), 401, "UNAUTHENTICATED", "")
	expect(t, do(h, http.MethodGet, path, "", asOrgB...), 403, "PERMISSION_DENIED", "")
	expect(t, do(h, http.MethodGet, path, "", asStranger...), 404, "NOT_FOUND", "")
	expect(t, do(h, http.MethodGet, "/v1/meetups/nope/survey-results", "", asOrg...), 404, "NOT_FOUND", "")
	expect(t, do(h, http.MethodGet, path+"?page=2", "", asOrg...), 422, "VALIDATION_FAILED", "UNKNOWN_FIELD")
	if rec := do(h, http.MethodGet, path, "", asAdmin...); rec.Code != http.StatusOK {
		t.Fatalf("an Admin reads any meetup: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, http.MethodGet, path, "", "X-Test-Role", "admin"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("a role with no member is no identity: %d", rec.Code)
	}
}

func chosenOf(t *testing.T, pool *pgxpool.Pool, id string) (slot, venue *string, day, status string) {
	t.Helper()
	err := pool.QueryRow(context.Background(), `SELECT chosen_slot, venue, date, status FROM meetups WHERE id = $1`, id).Scan(&slot, &venue, &day, &status)
	if err != nil {
		t.Fatal(err)
	}
	return slot, venue, day, status
}

func TestLockWritesTheTimeTheVenueTheDayAndTheStage(t *testing.T) {
	pool, h := seeded(t)
	rec := do(h, http.MethodPost, "/v1/meetups/m-vote/lock", `{"slot":"2026-12-30T15:00","venue":"v-hem-xanh"}`, asOrg...)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("headers %v", rec.Header())
	}
	var view map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	counts, _ := view["counts"].(map[string]any)
	if view["status"] != "locked" || view["chosen_slot"] != "2026-12-30T15:00" || view["venue"] != "v-hem-xanh" || view["date"] != "2026-12-30" ||
		view["venue_name"] != "Hẽm Xanh Coffee" || view["venue_area"] != "Bình Thạnh" || view["organizer_name"] != "Organizer" || view["invite_code"] != "vote-1" ||
		counts["invited_n"] != float64(6) || counts["responses"] != float64(5) || counts["going"] != float64(4) || counts["not_going"] != float64(1) {
		t.Fatalf("the Meetup: %v", view)
	}
	slot, venue, day, status := chosenOf(t, pool, "m-vote")
	if *slot != "2026-12-30T15:00" || *venue != "v-hem-xanh" || day != "2026-12-30" || status != "locked" {
		t.Fatalf("stored: %v %v %s %s", *slot, *venue, day, status)
	}

	// The same lock again changes nothing and still answers 200.
	if rec := do(h, http.MethodPost, "/v1/meetups/m-vote/lock", `{"slot":"2026-12-30T15:00","venue":"v-hem-xanh"}`, asOrg...); rec.Code != http.StatusOK {
		t.Fatalf("repeat: %d %s", rec.Code, rec.Body)
	}
	// A second lock with other values replaces them and keeps the stage.
	if rec := do(h, http.MethodPost, "/v1/meetups/m-vote/lock", `{"slot":"2026-12-31T10:00","venue":"v-tra-chieu"}`, asOrg...); rec.Code != http.StatusOK {
		t.Fatalf("re-lock: %d %s", rec.Code, rec.Body)
	}
	slot, venue, day, status = chosenOf(t, pool, "m-vote")
	if *slot != "2026-12-31T10:00" || *venue != "v-tra-chieu" || day != "2026-12-31" || status != "locked" {
		t.Fatalf("after re-lock: %v %v %s %s", *slot, *venue, day, status)
	}
	// An Admin may lock too.
	if rec := do(h, http.MethodPost, "/v1/meetups/m-vote/lock", `{"slot":"2026-12-30T15:00","venue":"v-hem-xanh"}`, asAdmin...); rec.Code != http.StatusOK {
		t.Fatalf("admin: %d %s", rec.Code, rec.Body)
	}
}

func TestLockKeepsTheStageOfAnOrderingMeetupAndTheVotes(t *testing.T) {
	pool, h := seeded(t)
	if _, err := pool.Exec(context.Background(), `UPDATE meetups SET status = 'ordering', chosen_slot = '2026-12-30T15:00', venue = 'v-hem-xanh' WHERE id = 'm-vote'`); err != nil {
		t.Fatal(err)
	}
	if rec := do(h, http.MethodPost, "/v1/meetups/m-vote/lock", `{"slot":"2026-12-31T10:00","venue":"v-tra-chieu"}`, asOrg...); rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	_, _, _, status := chosenOf(t, pool, "m-vote")
	var free int
	if err := pool.QueryRow(context.Background(), `SELECT cardinality(free_slots) FROM responses WHERE id = 'r-tuan'`).Scan(&free); err != nil || status != "ordering" || free != 2 {
		t.Fatalf("status %s, votes %d, %v", status, free, err)
	}
}

func TestLockRefusesValuesThatWereNotProposed(t *testing.T) {
	pool, h := seeded(t)
	lock := func(body string) *httptest.ResponseRecorder {
		return do(h, http.MethodPost, "/v1/meetups/m-vote/lock", body, asOrg...)
	}
	rec := lock(`{"slot":"2026-12-31T21:00","venue":"v-hem-xanh"}`)
	expect(t, rec, 422, "VALIDATION_FAILED", "NOT_IN_SET")
	if p := problemOf(t, rec); p.Error.Details[0].Field != "slot" {
		t.Fatalf("%+v", p)
	}
	rec = lock(`{"slot":"2026-12-30T15:00","venue":"v-nha-rang"}`)
	expect(t, rec, 422, "VALIDATION_FAILED", "NOT_IN_SET")
	if p := problemOf(t, rec); p.Error.Details[0].Field != "venue" {
		t.Fatalf("%+v", p)
	}
	rec = lock(`{"venue":"v-hem-xanh"}`)
	expect(t, rec, 422, "VALIDATION_FAILED", "REQUIRED")
	if p := problemOf(t, rec); p.Error.Details[0].Field != "slot" {
		t.Fatalf("%+v", p)
	}
	rec = lock(`{"slot":"2026-12-30T15:00"}`)
	expect(t, rec, 422, "VALIDATION_FAILED", "REQUIRED")
	if p := problemOf(t, rec); p.Error.Details[0].Field != "venue" {
		t.Fatalf("%+v", p)
	}
	expect(t, lock(`{"slot":"","venue":" "}`), 422, "VALIDATION_FAILED", "REQUIRED")
	if slot, venue, _, status := chosenOf(t, pool, "m-vote"); slot != nil || venue != nil || status != "surveying" {
		t.Fatalf("a refused lock changed the meetup: %v %v %s", slot, venue, status)
	}

	// With no proposed cafés any existing venue is allowed, and only those.
	open := func(venue string) *httptest.ResponseRecorder {
		return do(h, http.MethodPost, "/v1/meetups/m-open/lock", `{"slot":"2026-12-30T15:00","venue":"`+venue+`"}`, asOrg...)
	}
	expect(t, open("v-nowhere"), 422, "VALIDATION_FAILED", "NOT_IN_SET")
	if rec := open("v-nha-rang"); rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestLockPermissionsAndOrderOfChecks(t *testing.T) {
	pool, h := seeded(t)
	path := "/v1/meetups/m-vote/lock"
	body := `{"slot":"2026-12-30T15:00","venue":"v-hem-xanh"}`
	expect(t, do(h, http.MethodPost, path, body), 401, "UNAUTHENTICATED", "")
	// The session is checked before the body is read.
	expect(t, do(h, http.MethodPost, path, `{"note":"x"}`), 401, "UNAUTHENTICATED", "")
	expect(t, do(h, http.MethodPost, path, body, asOrgB...), 403, "PERMISSION_DENIED", "")
	expect(t, do(h, http.MethodPost, path, body, asStranger...), 404, "NOT_FOUND", "")
	expect(t, do(h, http.MethodPost, "/v1/meetups/nope/lock", body, asOrg...), 404, "NOT_FOUND", "")
	if slot, _, _, _ := chosenOf(t, pool, "m-vote"); slot != nil {
		t.Fatal("a refused lock changed the meetup")
	}
}

func TestLockBodyShape(t *testing.T) {
	pool, h := seeded(t)
	path := "/v1/meetups/m-vote/lock"
	rec := do(h, http.MethodPost, path, `{"slot":"2026-12-30T15:00","venue":"v-hem-xanh","note":"x"}`, asOrg...)
	expect(t, rec, 400, "MALFORMED_REQUEST", "UNKNOWN_FIELD")
	if p := problemOf(t, rec); p.Error.Details[0].Field != "note" {
		t.Fatalf("%+v", p)
	}
	rec = do(h, http.MethodPost, path, `{"slot":20261230,"venue":"v-hem-xanh"}`, asOrg...)
	expect(t, rec, 400, "MALFORMED_REQUEST", "INVALID_TYPE")
	if p := problemOf(t, rec); p.Error.Details[0].Field != "slot" {
		t.Fatalf("%+v", p)
	}
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"slot":"2026-12-30T15:00","venue":"v-hem-xanh"}`))
	req.Header.Set("Content-Type", "text/plain")
	req.Header.Set("X-Test-Member", "m-org")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	expect(t, rec, 400, "MALFORMED_REQUEST", "")
	expect(t, do(h, http.MethodPost, path, `{"date":"2026-12-30"}`, asOrg...), 400, "MALFORMED_REQUEST", "UNKNOWN_FIELD")
	if slot, _, _, _ := chosenOf(t, pool, "m-vote"); slot != nil {
		t.Fatal("a refused lock changed the meetup")
	}
}

func TestLockIsRefusedOnceOrdersAreLocked(t *testing.T) {
	pool, h := seeded(t)
	ctx := context.Background()
	if rec := do(h, http.MethodPost, "/v1/meetups/m-vote/lock", `{"slot":"2026-12-30T15:00","venue":"v-hem-xanh"}`, asOrg...); rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if _, err := pool.Exec(ctx, `UPDATE meetups SET orders_locked = true, status = 'ordering' WHERE id = 'm-vote'`); err != nil {
		t.Fatal(err)
	}
	rec := do(h, http.MethodPost, "/v1/meetups/m-vote/lock", `{"slot":"2026-12-31T10:00","venue":"v-tra-chieu"}`, asOrg...)
	expect(t, rec, 409, "CONFLICT", "ORDERS_LOCKED")
	if p := problemOf(t, rec); p.Error.Message == "" {
		t.Fatal("the refusal must say why")
	}
	if slot, venue, _, _ := chosenOf(t, pool, "m-vote"); *slot != "2026-12-30T15:00" || *venue != "v-hem-xanh" {
		t.Fatalf("a refused re-lock changed the meetup: %s %s", *slot, *venue)
	}
	// A value that is wrong is a 422 before it is a 409.
	expect(t, do(h, http.MethodPost, "/v1/meetups/m-vote/lock", `{"slot":"2026-12-31T21:00","venue":"v-tra-chieu"}`, asOrg...), 422, "VALIDATION_FAILED", "NOT_IN_SET")

	if _, err := pool.Exec(ctx, `UPDATE meetups SET orders_locked = false, status = 'split' WHERE id = 'm-vote'`); err != nil {
		t.Fatal(err)
	}
	expect(t, do(h, http.MethodPost, "/v1/meetups/m-vote/lock", `{"slot":"2026-12-31T10:00","venue":"v-tra-chieu"}`, asOrg...), 409, "CONFLICT", "STAGE_NOT_ALLOWED")
}

func TestAfterMidnightKeepsTheDayAsWritten(t *testing.T) {
	_, h := seeded(t)
	rec := do(h, http.MethodPost, "/v1/meetups/m-vote/lock", `{"slot":"2027-01-01T00:30","venue":"v-hem-xanh"}`, asOrg...)
	var view map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil || rec.Code != http.StatusOK || view["chosen_slot"] != "2027-01-01T00:30" || view["date"] != "2027-01-01" {
		t.Fatalf("%d %v %s", rec.Code, err, rec.Body)
	}
}

func TestTwoLocksAtOnceLeaveOneConsistentChoice(t *testing.T) {
	pool, h := seeded(t)
	bodies := []string{
		`{"slot":"2026-12-30T15:00","venue":"v-hem-xanh"}`,
		`{"slot":"2026-12-31T19:00","venue":"v-tra-chieu"}`,
	}
	var wg sync.WaitGroup
	codes := make([]int, len(bodies))
	for i, b := range bodies {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = do(h, http.MethodPost, "/v1/meetups/m-vote/lock", b, asOrg...).Code
		}()
	}
	wg.Wait()
	for _, c := range codes {
		if c != http.StatusOK {
			t.Fatalf("codes %v", codes)
		}
	}
	slot, venue, day, _ := chosenOf(t, pool, "m-vote")
	pair := *slot + " " + *venue
	if pair != "2026-12-30T15:00 v-hem-xanh" && pair != "2026-12-31T19:00 v-tra-chieu" {
		t.Fatalf("the two requests were mixed: %s", pair)
	}
	if day != (*slot)[:10] {
		t.Fatalf("day %s does not belong to %s", day, *slot)
	}
}

func TestAFailedQueryIs500AndAClosedDatabaseIs503(t *testing.T) {
	pool, h := seeded(t)
	if _, err := pool.Exec(context.Background(), `ALTER TABLE responses RENAME TO responses_away`); err != nil {
		t.Fatal(err)
	}
	rec := do(h, http.MethodGet, "/v1/meetups/m-vote/survey-results", "", asOrg...)
	expect(t, rec, 500, "INTERNAL", "")
	if strings.Contains(rec.Body.String(), "responses") {
		t.Fatalf("the answer names a table: %s", rec.Body)
	}
	pool.Close()
	expect(t, do(h, http.MethodGet, "/v1/meetups/m-vote/survey-results", "", asOrg...), 503, "UNAVAILABLE", "")
	expect(t, do(h, http.MethodPost, "/v1/meetups/m-vote/lock", `{"slot":"2026-12-30T15:00","venue":"v-hem-xanh"}`, asOrg...), 503, "UNAVAILABLE", "")
}
