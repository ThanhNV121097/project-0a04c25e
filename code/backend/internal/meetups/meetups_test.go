package meetups_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/collections"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/meetups"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/migrate"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/responses"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/seed"
	"github.com/ThanhNV121097/project-0a04c25e/backend/migrations"
	seeddata "github.com/ThanhNV121097/project-0a04c25e/backend/seed"
)

type env struct {
	pool *pgxpool.Pool
	h    http.Handler
}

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

var (
	linh  = []string{"X-Test-Role", "organizer", "X-Test-Member", "m-linh"}
	an    = []string{"X-Test-Role", "organizer", "X-Test-Member", "m-an"}
	bao   = []string{"X-Test-Role", "organizer", "X-Test-Member", "m-bao"}
	chi   = []string{"X-Test-Role", "organizer", "X-Test-Member", "m-chi"}
	nam   = []string{"X-Test-Role", "organizer", "X-Test-Member", "m-nam"}
	admin = []string{"X-Test-Role", "admin", "X-Test-Member", "m-minh"}
)

// setup is a migrated database of this test's own, seeded with the design's
// examples, behind the routes main mounts.
func setup(t *testing.T) *env {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	root, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	// Kept in public: an extension made inside one test's schema goes with it, and the
	// packages' tests share a database.
	_, _ = root.Exec(ctx, `CREATE EXTENSION IF NOT EXISTS unaccent SCHEMA public`)
	schema := fmt.Sprintf("t_%d", os.Getpid()) + strings.ToLower(strings.ReplaceAll(t.Name(), "/", "_"))
	if len(schema) > 60 {
		schema = schema[:60]
	}
	if _, err := root.Exec(ctx, strings.Join([]string{`CREATE SCHEMA `, schema}, "")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = root.Exec(context.Background(), strings.Join([]string{`DROP SCHEMA `, schema, ` CASCADE`}, ""))
		root.Close()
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
	if err := seed.Run(ctx, pool, seed.Options{Files: layered{os.DirFS("../seed/testdata"), seeddata.Files}}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("UPLOAD_DIR", t.TempDir())
	sessions := collections.SessionFunc(func(r *http.Request) (collections.Caller, error) {
		return collections.Caller{MemberID: r.Header.Get("X-Test-Member"), Role: r.Header.Get("X-Test-Role")}, nil
	})
	api := collections.New(pool, sessions)
	mux := http.NewServeMux()
	api.Register(mux)
	meetups.New(pool, sessions, api).Register(mux)
	responses.New(pool, sessions, api).Register(mux) // a member's answer is the survey story's typed route
	return &env{pool: pool, h: apikit.RequestID(apikit.PathGuard(mux))}
}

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
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	var out map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s %s: not JSON: %v: %s", method, target, err, rec.Body.String())
		}
	}
	return rec.Code, out, rec.Header()
}

func errCode(out map[string]any) string {
	e, _ := out["error"].(map[string]any)
	c, _ := e["code"].(string)
	return c
}

func errField(out map[string]any) string {
	e, _ := out["error"].(map[string]any)
	d, _ := e["details"].([]any)
	if len(d) == 0 {
		return ""
	}
	f, _ := d[0].(map[string]any)["field"].(string)
	return f
}

func ids(out map[string]any) []string {
	var res []string
	rows, _ := out["items"].([]any)
	for _, r := range rows {
		res = append(res, r.(map[string]any)["id"].(string))
	}
	return res
}

func create(t *testing.T, e *env, name string, who []string) map[string]any {
	t.Helper()
	code, out, _ := e.do(t, http.MethodPost, "/v1/meetups", map[string]any{"name": name, "slots": []string{"2026-12-30T15:00"}}, who...)
	if code != http.StatusCreated {
		t.Fatalf("create %q: %d %v", name, code, out)
	}
	return out
}

func TestCreateSetsWhatTheServerOwns(t *testing.T) {
	e := setup(t)
	body := map[string]any{
		"name": "Friday coffee", "description": "after work", "organizer": "m-bao",
		"slots": []string{"2026-12-31T10:00", "2026-12-30T15:00"}, "venue_options": []string{"v-hem-xanh"},
	}
	code, out, hdr := e.do(t, http.MethodPost, "/v1/meetups", body, linh...)
	if code != http.StatusCreated || hdr.Get("Location") != "/v1/meetups/"+out["id"].(string) {
		t.Fatalf("create: %d %v %q", code, out, hdr.Get("Location"))
	}
	if out["status"] != "surveying" || out["organizer"] != "m-linh" || out["organizer_name"] != "Linh Nguyen" || out["orders_locked"] != false ||
		out["invited"] != float64(0) || out["bill_total"] != float64(0) || out["date"] != "2026-12-30" || out["split_mode"] != "by_order" {
		t.Errorf("server-set values: %v", out)
	}
	if got := fmt.Sprint(out["slots"]); got != "[2026-12-30T15:00 2026-12-31T10:00]" {
		t.Errorf("slots are stored sorted: %s", got)
	}
	counts := out["counts"].(map[string]any)
	for k, v := range counts {
		if v != float64(0) {
			t.Errorf("a new meetup has counts.%s = %v", k, v)
		}
	}
	second := create(t, e, "Friday coffee", linh)
	a, b := out["invite_code"].(string), second["invite_code"].(string)
	if a == b || len(a) != 12 || strings.Trim(a, "ABCDEFGHJKLMNPQRSTUVWXYZ23456789") != "" || strings.Contains(strings.ToLower(a), "friday") {
		t.Errorf("invite codes: %q %q", a, b)
	}
}

func TestCreateRefusesBadInputAndNamesTheField(t *testing.T) {
	e := setup(t)
	slots := []string{"2026-12-30T15:00"}
	cases := []struct {
		label string
		body  map[string]any
		want  int
		field string
	}{
		{"name 81", map[string]any{"name": strings.Repeat("a", 81), "slots": slots}, 422, "name"},
		{"no name", map[string]any{"name": "  ", "slots": slots}, 422, "name"},
		{"description 601", map[string]any{"name": "x", "description": strings.Repeat("a", 601), "slots": slots}, 422, "description"},
		{"no slots", map[string]any{"name": "x", "slots": []string{}}, 422, "slots"},
		{"missing slots", map[string]any{"name": "x"}, 422, "slots"},
		{"impossible day", map[string]any{"name": "x", "slots": []string{"2026-02-30T15:00"}}, 422, "slots"},
		{"short hour", map[string]any{"name": "x", "slots": []string{"2026-12-30T7:00"}}, 422, "slots"},
		{"same time twice", map[string]any{"name": "x", "slots": []string{"2026-12-30T15:00", "2026-12-30T15:00"}}, 422, "slots"},
		{"no such café", map[string]any{"name": "x", "slots": slots, "venue_options": []string{"nope"}}, 422, "venue_options"},
		{"café twice", map[string]any{"name": "x", "slots": slots, "venue_options": []string{"v-hem-xanh", "v-hem-xanh"}}, 422, "venue_options"},
		{"status sent", map[string]any{"name": "x", "slots": slots, "status": "settled"}, 400, "status"},
		{"invited sent", map[string]any{"name": "x", "slots": slots, "invited_guests": 3}, 400, "invited_guests"},
	}
	for _, c := range cases {
		code, out, _ := e.do(t, http.MethodPost, "/v1/meetups", c.body, linh...)
		if code != c.want || errField(out) != c.field {
			t.Errorf("%s: %d field %q (%v)", c.label, code, errField(out), out)
		}
	}
	code, out, _ := e.do(t, http.MethodPost, "/v1/meetups", map[string]any{"name": strings.Repeat("ạ", 80), "description": strings.Repeat("b", 600), "slots": slots}, linh...)
	if code != http.StatusCreated || len([]rune(out["name"].(string))) != 80 || len(out["description"].(string)) != 600 {
		t.Errorf("limits are accepted: %d %v", code, out)
	}
	if code, _, _ := e.do(t, http.MethodPost, "/v1/meetups", map[string]any{"name": "x", "slots": slots}); code != http.StatusUnauthorized {
		t.Errorf("anonymous create: %d", code)
	}
}

func TestAMeetupIsVisibleToItsOrganizerAndToThoseWhoAnswered(t *testing.T) {
	e := setup(t)
	mine := create(t, e, "A-only", linh)["id"].(string)
	if code, out, _ := e.do(t, http.MethodGet, "/v1/meetups/"+mine, nil, bao...); code != http.StatusNotFound || errCode(out) != "NOT_FOUND" || strings.Contains(fmt.Sprint(out), "A-only") {
		t.Errorf("a stranger's read: %d %v", code, out)
	}
	_, unknown, _ := e.do(t, http.MethodGet, "/v1/meetups/nope", nil, bao...)
	_, hidden, _ := e.do(t, http.MethodGet, "/v1/meetups/"+mine, nil, bao...)
	delete(unknown["error"].(map[string]any), "request_id")
	delete(hidden["error"].(map[string]any), "request_id")
	if fmt.Sprint(unknown) != fmt.Sprint(hidden) {
		t.Errorf("a hidden meetup answers differently from an unknown one: %v / %v", hidden, unknown)
	}
	_, list, _ := e.do(t, http.MethodGet, "/v1/meetups?limit=100", nil, bao...)
	if slices.Contains(ids(list), mine) || !slices.Contains(ids(list), "m-14") {
		t.Errorf("bao's list: %v", ids(list))
	}
	if code, _, _ := e.do(t, http.MethodGet, "/v1/meetups/"+mine, nil, admin...); code != http.StatusOK {
		t.Errorf("an Admin reads any meetup: %d", code)
	}
	if code, _, _ := e.do(t, http.MethodGet, "/v1/meetups", nil); code != http.StatusUnauthorized {
		t.Errorf("anonymous list: %d", code)
	}
	if code, _, _ := e.do(t, http.MethodGet, "/v1/meetups/m-14", nil); code != http.StatusUnauthorized {
		t.Errorf("anonymous read: %d", code)
	}
	if code, out, _ := e.do(t, http.MethodGet, "/v1/meetups?scope=all", nil, bao...); code != http.StatusForbidden || errCode(out) != "PERMISSION_DENIED" {
		t.Errorf("scope=all by an Organizer: %d", code)
	}
}

func TestTheListPagesSortsAndFilters(t *testing.T) {
	e := setup(t)
	for i := 0; i < 12; i++ {
		code, _, _ := e.do(t, http.MethodPost, "/v1/meetups", map[string]any{
			"name": fmt.Sprintf("Plan %02d", i), "description": "bring the laptop", "slots": []string{fmt.Sprintf("2027-03-%02dT15:00", i+1)},
		}, nam...)
		if code != http.StatusCreated {
			t.Fatalf("create %d: %d", i, code)
		}
	}
	_, out, _ := e.do(t, http.MethodGet, "/v1/meetups?page=1&limit=10", nil, nam...)
	rows := ids(out)
	if len(rows) != 10 || out["total"] != float64(12) {
		t.Fatalf("page 1: %d rows, total %v", len(rows), out["total"])
	}
	first := out["items"].([]any)[0].(map[string]any)
	if first["date"] != "2027-03-12" {
		t.Errorf("newest day first: %v", first["date"])
	}
	_, out, _ = e.do(t, http.MethodGet, "/v1/meetups?limit=50&sort=date", nil, nam...)
	if got := out["items"].([]any)[0].(map[string]any)["date"]; got != "2027-03-01" || len(ids(out)) != 12 {
		t.Errorf("sort=date: %v", got)
	}
	_, out, _ = e.do(t, http.MethodGet, "/v1/meetups?q=LAPTOP&limit=100", nil, nam...)
	if out["total"] != float64(12) {
		t.Errorf("q matches the description: %v", out["total"])
	}
	_, out, _ = e.do(t, http.MethodGet, "/v1/meetups?q=plan%2005", nil, nam...)
	if out["total"] != float64(1) {
		t.Errorf("q matches every word: %v", out["total"])
	}
	_, out, _ = e.do(t, http.MethodGet, "/v1/meetups?status=locked", nil, nam...)
	if out["total"] != float64(0) {
		t.Errorf("status=locked: %v", out["total"])
	}
	if code, out, _ := e.do(t, http.MethodGet, "/v1/meetups?status=bogus", nil, nam...); code != http.StatusUnprocessableEntity || errField(out) != "status" {
		t.Errorf("unknown stage: %d %v", code, out)
	}
	_, out, _ = e.do(t, http.MethodGet, "/v1/meetups?sort=-status&limit=100", nil, linh...)
	rank := map[string]int{"surveying": 0, "locked": 1, "ordering": 2, "split": 3, "settled": 4}
	prev := 5
	for _, row := range out["items"].([]any) {
		r := rank[row.(map[string]any)["status"].(string)]
		if r > prev {
			t.Fatalf("sort=-status is not in journey order: %v", ids(out))
		}
		prev = r
	}
	_, out, _ = e.do(t, http.MethodGet, "/v1/meetups?sort=-invited_n&limit=100", nil, linh...)
	last := float64(1 << 30)
	for _, row := range out["items"].([]any) {
		n := row.(map[string]any)["counts"].(map[string]any)["invited_n"].(float64)
		if n > last {
			t.Fatalf("sort=-invited_n is not in order of N: %v", ids(out))
		}
		last = n
	}
}

func TestCountsFollowTheOneDefinitionOfInvited(t *testing.T) {
	e := setup(t)
	_, m14, _ := e.do(t, http.MethodGet, "/v1/meetups/m-14", nil, linh...)
	counts := m14["counts"].(map[string]any)
	want := map[string]float64{"invited_n": 7, "responses": 6, "going": 5, "not_going": 1, "no_answer": 1, "waiting": 1}
	for k, v := range want {
		if counts[k] != v {
			t.Errorf("counts.%s = %v, want %v", k, counts[k], v)
		}
	}
	if m14["venue_name"] == nil || m14["venue_area"] == nil {
		t.Errorf("a locked venue is named: %v", m14)
	}
	// 2 invited, 3 responses: N is 3, nobody is waiting.
	if _, err := e.pool.Exec(context.Background(), `UPDATE meetups SET invited = 2 WHERE id = 'm-15'`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(context.Background(), `DELETE FROM responses WHERE meetup = 'm-15' AND id NOT IN (SELECT id FROM responses WHERE meetup = 'm-15' ORDER BY id LIMIT 3)`); err != nil {
		t.Fatal(err)
	}
	_, m15, _ := e.do(t, http.MethodGet, "/v1/meetups/m-15", nil, admin...)
	c := m15["counts"].(map[string]any)
	if c["invited_n"] != float64(3) || c["waiting"] != float64(0) || c["responses"] != float64(3) {
		t.Errorf("invited 2 with 3 responses: %v", c)
	}
}

func TestStageCountsCoverTheCallersMeetups(t *testing.T) {
	e := setup(t)
	_, before, _ := e.do(t, http.MethodGet, "/v1/meetup-stages", nil, an...)
	create(t, e, "Another surveying", an)
	code, out, _ := e.do(t, http.MethodGet, "/v1/meetup-stages", nil, an...)
	counts, _ := out["counts"].(map[string]any)
	was, _ := before["counts"].(map[string]any)
	if code != http.StatusOK || len(counts) != 5 || out["total"] != before["total"].(float64)+1 || counts["surveying"] != was["surveying"].(float64)+1 || counts["locked"] != was["locked"] {
		t.Errorf("stages: %d %v after %v", code, out, before)
	}
	var sum float64
	for _, v := range counts {
		sum += v.(float64)
	}
	if sum != out["total"] {
		t.Errorf("the stages add up to %v, not %v", sum, out["total"])
	}
	if code, _, _ := e.do(t, http.MethodGet, "/v1/meetup-stages", nil); code != http.StatusUnauthorized {
		t.Errorf("anonymous stages: %d", code)
	}
}

func TestOnlyTheOrganizerChangesAMeetup(t *testing.T) {
	e := setup(t)
	id := create(t, e, "Owned", linh)["id"].(string)
	if code, out, _ := e.do(t, http.MethodPut, "/v1/meetups/"+id, map[string]any{"name": "Hijacked"}, bao...); code != http.StatusForbidden || errCode(out) != "PERMISSION_DENIED" {
		t.Errorf("another Organizer: %d %v", code, out)
	}
	if code, _, _ := e.do(t, http.MethodPut, "/v1/meetups/"+id, map[string]any{"name": "Hijacked"}); code != http.StatusUnauthorized {
		t.Errorf("anonymous: %d", code)
	}
	if code, _, _ := e.do(t, http.MethodPut, "/v1/meetups/nope", map[string]any{"name": "x"}, bao...); code != http.StatusNotFound {
		t.Errorf("unknown id: %d", code)
	}
	if _, got, _ := e.do(t, http.MethodGet, "/v1/meetups/"+id, nil, linh...); got["name"] != "Owned" {
		t.Errorf("a refused change changed the meetup: %v", got["name"])
	}
	code, out, _ := e.do(t, http.MethodPut, "/v1/meetups/"+id, map[string]any{"name": "Renamed", "slots": []string{"2027-01-02T10:00", "2027-01-01T10:00"}}, linh...)
	if code != http.StatusOK || out["name"] != "Renamed" || out["date"] != "2027-01-01" {
		t.Errorf("the organizer's change: %d %v", code, out)
	}
	for _, field := range []string{"status", "organizer", "invited", "invite_code"} {
		if code, out, _ := e.do(t, http.MethodPut, "/v1/meetups/"+id, map[string]any{field: "x"}, linh...); code != http.StatusBadRequest || errField(out) != field {
			t.Errorf("%s by an Organizer: %d %v", field, code, out)
		}
	}
	if code, out, _ := e.do(t, http.MethodPut, "/v1/meetups/m-14", map[string]any{"slots": []string{"2027-01-01T10:00"}}, linh...); code != http.StatusConflict {
		t.Errorf("the times of an ordering meetup: %d %v", code, out)
	}
	if code, _, _ := e.do(t, http.MethodPut, "/v1/meetups/m-15", map[string]any{"slots": []string{"2027-01-09T19:00", "2027-01-10T10:00", "2027-01-10T15:00"}}, linh...); code != http.StatusConflict {
		t.Errorf("a time somebody voted for was removed: %d", code)
	}
	if code, _, _ := e.do(t, http.MethodPut, "/v1/meetups/m-15", map[string]any{"slots": []string{"2027-01-09T15:00", "2027-01-09T19:00", "2027-01-10T10:00", "2027-01-10T15:00", "2027-01-11T10:00"}}, linh...); code != http.StatusOK {
		t.Errorf("adding a time: %d", code)
	}
}

func TestAVenueAddedFromTheFormIsTheAdminsToChange(t *testing.T) {
	e := setup(t)
	code, out, hdr := e.do(t, http.MethodPost, "/v1/venues", map[string]any{"name": "Highlands Nguyễn Huệ", "area": "District 1"}, linh...)
	if code != http.StatusCreated || out["kind"] != "coffee" || out["area"] != "District 1" || hdr.Get("Location") != "/v1/venues/"+out["id"].(string) {
		t.Fatalf("venue: %d %v", code, out)
	}
	if _, has := out["created_by"]; has {
		t.Error("created_by is returned")
	}
	id := out["id"].(string)
	for who, h := range map[string][]string{"creator": linh, "other": bao} {
		if code, _, _ := e.do(t, http.MethodPut, "/v1/venues/"+id, map[string]any{"name": "Renamed"}, h...); code != http.StatusForbidden {
			t.Errorf("PUT by the %s: %d", who, code)
		}
		if code, _, _ := e.do(t, http.MethodDelete, "/v1/venues/"+id, nil, h...); code != http.StatusForbidden {
			t.Errorf("DELETE by the %s: %d", who, code)
		}
	}
	if code, _, _ := e.do(t, http.MethodPut, "/v1/venues/nope", map[string]any{"name": "x"}, linh...); code != http.StatusNotFound {
		t.Errorf("unknown venue: %d", code)
	}
	if code, _, _ := e.do(t, http.MethodPut, "/v1/venues/"+id, map[string]any{"name": "Renamed"}, admin...); code != http.StatusOK {
		t.Errorf("the Admin changes it: %d", code)
	}
	for label, c := range map[string]struct {
		body  map[string]any
		want  int
		field string
	}{
		"empty name":   {map[string]any{"name": " ", "area": "x"}, 422, "name"},
		"long area":    {map[string]any{"name": "x", "area": strings.Repeat("a", 61)}, 422, "area"},
		"kind sent":    {map[string]any{"name": "x", "kind": "tea"}, 400, "kind"},
		"unknown":      {map[string]any{"name": "x", "colour": "red"}, 400, "colour"},
		"no area":      {map[string]any{"name": "Just a name"}, 201, ""},
		"name only 80": {map[string]any{"name": strings.Repeat("a", 80)}, 201, ""},
	} {
		if code, out, _ := e.do(t, http.MethodPost, "/v1/venues", c.body, linh...); code != c.want || errField(out) != c.field {
			t.Errorf("%s: %d %v", label, code, out)
		}
	}
	if code, _, _ := e.do(t, http.MethodPost, "/v1/venues", map[string]any{"name": "x"}); code != http.StatusUnauthorized {
		t.Errorf("anonymous venue: %d", code)
	}
}

func TestAMemberChangesOnlyTheirOwnAnswer(t *testing.T) {
	e := setup(t)
	code, out, _ := e.do(t, http.MethodPut, "/v1/responses/r-14-an", map[string]any{"rsvp": "not_going"}, an...)
	if code != http.StatusOK || out["rsvp"] != "not_going" || len(out["free_slots"].([]any)) != 0 {
		t.Fatalf("own answer: %d %v", code, out)
	}
	if code, _, _ := e.do(t, http.MethodPut, "/v1/responses/r-14-bao", map[string]any{"rsvp": "not_going"}, an...); code != http.StatusForbidden {
		t.Errorf("another's answer: %d", code)
	}
	if code, out, _ := e.do(t, http.MethodPut, "/v1/responses/r-14-an", map[string]any{"rsvp": "going", "meetup": "m-15"}, an...); code != http.StatusBadRequest || errField(out) != "meetup" {
		t.Errorf("another field: %d %v", code, out)
	}
	if code, _, _ := e.do(t, http.MethodPut, "/v1/responses/r-14-an", map[string]any{"rsvp": "maybe"}, an...); code != http.StatusUnprocessableEntity {
		t.Errorf("a bad value: %d", code)
	}
	if code, _, _ := e.do(t, http.MethodPut, "/v1/responses/nope", map[string]any{"rsvp": "going"}, an...); code != http.StatusNotFound {
		t.Errorf("unknown answer: %d", code)
	}
	_, row, _ := e.do(t, http.MethodGet, "/v1/responses/r-14-bao", nil, admin...)
	if row["rsvp"] != "going" {
		t.Errorf("someone else's answer changed: %v", row["rsvp"])
	}
	m := create(t, e, "Answer by code", linh)
	post := map[string]any{"invite_code": m["invite_code"], "name": "Chi Vo", "rsvp": "going"}
	code, created, _ := e.do(t, http.MethodPost, "/v1/responses", post, chi...)
	if code != http.StatusCreated || created["member"] != "m-chi" || created["meetup"] != m["id"] {
		t.Fatalf("answer by invite code: %d %v", code, created)
	}
	if code, _, _ := e.do(t, http.MethodPost, "/v1/responses", post, chi...); code != http.StatusConflict {
		t.Errorf("a second answer: %d", code)
	}
	_, seen, _ := e.do(t, http.MethodGet, "/v1/meetups/"+m["id"].(string), nil, chi...)
	if seen["counts"].(map[string]any)["going"] != float64(1) {
		t.Errorf("the answering member sees the meetup and its counts: %v", seen["counts"])
	}
	if code, out, _ := e.do(t, http.MethodPost, "/v1/responses", map[string]any{"invite_code": "NOPE", "name": "x"}, chi...); code != http.StatusNotFound {
		t.Errorf("unknown code: %d %v", code, out)
	}
}

func TestAFailedQueryIs500AndLeaksNothing(t *testing.T) {
	e := setup(t)
	if _, err := e.pool.Exec(context.Background(), `ALTER TABLE meetups RENAME TO meetups_gone`); err != nil {
		t.Fatal(err)
	}
	code, out, _ := e.do(t, http.MethodPost, "/v1/meetups", map[string]any{"name": "x", "slots": []string{"2026-12-30T15:00"}}, linh...)
	if code != http.StatusInternalServerError || errCode(out) != "INTERNAL" || strings.Contains(fmt.Sprint(out), "meetups") {
		t.Errorf("failed insert: %d %v", code, out)
	}
	e.pool.Close()
	code, out, _ = e.do(t, http.MethodPost, "/v1/meetups", map[string]any{"name": "x", "slots": []string{"2026-12-30T15:00"}}, linh...)
	if code != http.StatusServiceUnavailable || errCode(out) != "UNAVAILABLE" {
		t.Errorf("closed pool: %d %v", code, out)
	}
}

func TestAnAdminWhoNamesNoOrganizerOrganizesTheMeetupThemself(t *testing.T) {
	e := setup(t)
	code, out, _ := e.do(t, http.MethodPost, "/v1/meetups", map[string]any{
		"name": "Admin's coffee", "slots": []string{"2026-12-30T15:00"},
	}, admin...)
	if code != http.StatusCreated {
		t.Fatalf("an Admin's New meetup form: %d %v", code, out)
	}
	if out["organizer"] != "m-minh" || out["status"] != "surveying" || len(fmt.Sprint(out["invite_code"])) != 12 {
		t.Errorf("organizer %v, status %v, invite_code %v", out["organizer"], out["status"], out["invite_code"])
	}
	code, out, _ = e.do(t, http.MethodPost, "/v1/meetups", map[string]any{
		"name": "For Bao", "organizer": "m-bao", "slots": []string{"2026-12-30T15:00"},
	}, admin...)
	if code != http.StatusCreated || out["organizer"] != "m-bao" {
		t.Errorf("an Admin naming an organizer: %d, organizer %v", code, out["organizer"])
	}
}
