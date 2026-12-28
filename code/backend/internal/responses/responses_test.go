package responses_test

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
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/collections"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/invites"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/migrate"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/responses"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/seed"
	"github.com/ThanhNV121097/project-0a04c25e/backend/migrations"
	seeddata "github.com/ThanhNV121097/project-0a04c25e/backend/seed"
)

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

type env struct {
	pool *pgxpool.Pool
	h    http.Handler
}

// setup is a migrated database of this test's own, seeded with the design's examples.
// The test says who is calling with X-Test-Member and X-Test-Role.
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
	schema := fmt.Sprintf("r_%d_%s", os.Getpid(), strings.ToLower(strings.ReplaceAll(t.Name(), "/", "_")))
	if len(schema) > 60 {
		schema = schema[:60]
	}
	if _, err := admin.Exec(ctx, strings.Join([]string{"CREATE SCHEMA ", schema}, "")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), strings.Join([]string{"DROP SCHEMA ", schema, " CASCADE"}, ""))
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
	if err := seed.Run(ctx, pool, seed.Options{Files: layered{os.DirFS("../seed/testdata"), seeddata.Files}}); err != nil {
		t.Fatal(err)
	}
	sessions := collections.SessionFunc(func(r *http.Request) (collections.Caller, error) {
		return collections.Caller{MemberID: r.Header.Get("X-Test-Member"), Role: r.Header.Get("X-Test-Role")}, nil
	})
	api := collections.New(pool, sessions)
	mux := http.NewServeMux()
	api.Register(mux)
	responses.New(pool, sessions, api).Register(mux)
	invites.New(pool, sessions).Register(mux)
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
	if rec.Body.Len() > 0 && strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s %s: not JSON: %v: %s", method, target, err, rec.Body.String())
		}
	}
	return rec.Code, out, rec.Header()
}

var (
	asAdmin = []string{"X-Test-Role", "admin", "X-Test-Member", "m-minh"}
	asLinh  = []string{"X-Test-Role", "organizer", "X-Test-Member", "m-linh"} // organises m-14 and m-15
	asAn    = []string{"X-Test-Role", "organizer", "X-Test-Member", "m-an"}   // organises m-16
	asDuy   = []string{"X-Test-Role", "organizer", "X-Test-Member", "m-duy"} // answered m-14 and m-16, not m-15
)

func guest(extra map[string]any) map[string]any {
	body := map[string]any{"invite_code": "tet-tea", "name": "Tuan", "rsvp": "going", "free_slots": []string{"2027-01-09T15:00"}, "area": "District 3", "budget": 50000}
	for k, v := range extra {
		body[k] = v
	}
	return body
}

func errCode(out map[string]any) (field, code string) {
	e, _ := out["error"].(map[string]any)
	d, _ := e["details"].([]any)
	if len(d) == 0 {
		return "", ""
	}
	m, _ := d[0].(map[string]any)
	field, _ = m["field"].(string)
	code, _ = m["code"].(string)
	return field, code
}

func answer(t *testing.T, e *env, body map[string]any, headers ...string) (id, token string) {
	t.Helper()
	code, out, _ := e.do(t, http.MethodPost, "/v1/responses", body, headers...)
	if code != http.StatusCreated {
		t.Fatalf("answer: %d %v", code, out)
	}
	token, _ = out["personal_token"].(string)
	return out["id"].(string), token
}

func TestTheInviteOpensForAnyoneAndOnlyForARealCode(t *testing.T) {
	e := setup(t)
	for _, code := range []string{"nope", "a%20b", strings.Repeat("a", 41)} {
		if status, _, _ := e.do(t, http.MethodGet, "/v1/invites/"+code, nil); status != http.StatusNotFound {
			t.Errorf("code %q: %d", code, status)
		}
	}
	status, out, hdr := e.do(t, http.MethodGet, "/v1/invites/yec-1230", nil)
	meetup, _ := out["meetup"].(map[string]any)
	venue, _ := out["venue"].(map[string]any)
	if status != http.StatusOK || meetup["chosen_slot"] != "2026-12-30T15:00" || meetup["organizer_name"] != "Linh Nguyen" || venue["id"] != "v-tra-chieu" {
		t.Errorf("locked invite: %d %v", status, out)
	}
	if hdr.Get("Cache-Control") != "no-store" || out["me"].(map[string]any)["response"] != nil {
		t.Errorf("headers %v me %v", hdr, out["me"])
	}
	_, out, _ = e.do(t, http.MethodGet, "/v1/invites/tet-tea", nil)
	meetup, _ = out["meetup"].(map[string]any)
	if len(meetup["slots"].([]any)) != 4 || meetup["chosen_slot"] != nil || out["venue"] != nil {
		t.Errorf("open invite: %v", out)
	}
}

func TestAGuestAnswersGetsAPrivateTokenAndComesBack(t *testing.T) {
	e := setup(t)
	status, out, hdr := e.do(t, http.MethodPost, "/v1/responses", guest(nil))
	token, _ := out["personal_token"].(string)
	id, _ := out["id"].(string)
	if status != http.StatusCreated || len(token) != 32 || out["member"] != nil || hdr.Get("Location") != "/v1/responses/"+id {
		t.Fatalf("create: %d %v %v", status, out, hdr)
	}
	var stored string
	if err := e.pool.QueryRow(context.Background(), `SELECT token_hash FROM responses WHERE id = $1`, id).Scan(&stored); err != nil || stored != responses.HashToken(token) || stored == token {
		t.Errorf("stored hash %q for token %q: %v", stored, token, err)
	}
	_, other := answer(t, e, guest(map[string]any{"name": "Other"}))
	if other == token {
		t.Error("two answers share a token")
	}
	_, read, _ := e.do(t, http.MethodGet, "/v1/invites/tet-tea", nil, "X-Guest-Token", token)
	mine := read["me"].(map[string]any)["response"].(map[string]any)
	if mine["area"] != "District 3" || mine["budget"] != float64(50000) || mine["name"] != "Tuan" || mine["personal_token"] != nil {
		t.Errorf("me.response: %v", mine)
	}
	for label, header := range map[string]string{"another browser": "", "a made-up token": strings.Repeat("x", 32)} {
		hs := []string{}
		if header != "" {
			hs = []string{"X-Guest-Token", header}
		}
		_, read, _ = e.do(t, http.MethodGet, "/v1/invites/tet-tea", nil, hs...)
		if read["me"].(map[string]any)["response"] != nil {
			t.Errorf("%s sees an answer", label)
		}
	}
	// A token of a row in another meetup names nothing here.
	_, read, _ = e.do(t, http.MethodGet, "/v1/invites/yec-1230", nil, "X-Guest-Token", token)
	if read["me"].(map[string]any)["response"] != nil {
		t.Error("a token works in another meetup")
	}
}

func TestAnAnswerIsCheckedAtItsLimitsAndRefusesUnknownFields(t *testing.T) {
	e := setup(t)
	at := guest(map[string]any{"name": strings.Repeat("n", 80), "area": strings.Repeat("a", 60), "favourites": strings.Repeat("f", 120), "allergies": strings.Repeat("l", 120)})
	if status, out, _ := e.do(t, http.MethodPost, "/v1/responses", at); status != http.StatusCreated {
		t.Fatalf("at the limit: %d %v", status, out)
	}
	cases := []struct {
		label string
		body  map[string]any
		field string
		code  string
	}{
		{"name over", guest(map[string]any{"name": strings.Repeat("n", 81)}), "name", "TOO_LONG"},
		{"area over", guest(map[string]any{"area": strings.Repeat("a", 61)}), "area", "TOO_LONG"},
		{"favourites over", guest(map[string]any{"favourites": strings.Repeat("f", 121)}), "favourites", "TOO_LONG"},
		{"allergies over", guest(map[string]any{"allergies": strings.Repeat("l", 121)}), "allergies", "TOO_LONG"},
		{"empty name", guest(map[string]any{"name": "  "}), "name", "REQUIRED"},
		{"no rsvp", guest(map[string]any{"rsvp": nil}), "rsvp", "REQUIRED"},
		{"pending", guest(map[string]any{"rsvp": "pending"}), "rsvp", "NOT_ALLOWED_VALUE"},
		{"not going with a slot", guest(map[string]any{"rsvp": "not_going"}), "free_slots", "NOT_ALLOWED_VALUE"},
		{"a slot nobody proposed", guest(map[string]any{"free_slots": []string{"2030-01-01T10:00"}}), "free_slots", "NOT_IN_SET"},
		{"a slot twice", guest(map[string]any{"free_slots": []string{"2027-01-09T15:00", "2027-01-09T15:00"}}), "free_slots", "DUPLICATE"},
		{"budget below zero", guest(map[string]any{"budget": -1}), "budget", "OUT_OF_RANGE"},
		{"budget as text", guest(map[string]any{"budget": "lots"}), "budget", "INVALID_TYPE"},
	}
	for _, c := range cases {
		status, out, _ := e.do(t, http.MethodPost, "/v1/responses", c.body)
		if field, code := errCode(out); status != http.StatusUnprocessableEntity || field != c.field || code != c.code {
			t.Errorf("%s: %d %s %s", c.label, status, field, code)
		}
	}
	for _, key := range []string{"member", "id", "reminder_contact", "token_hash", "_source"} {
		status, out, _ := e.do(t, http.MethodPost, "/v1/responses", guest(map[string]any{key: "x"}))
		if field, code := errCode(out); status != http.StatusBadRequest || field != key || code != "UNKNOWN_FIELD" {
			t.Errorf("field %s: %d %s %s", key, status, field, code)
		}
	}
	if status, _, _ := e.do(t, http.MethodPost, "/v1/responses", guest(map[string]any{"invite_code": "nope"})); status != http.StatusNotFound {
		t.Errorf("unknown code: %d", status)
	}
}

func TestOnlyTheOwnerChangesAnAnswerAndNotGoingEmptiesTheSlots(t *testing.T) {
	e := setup(t)
	idA, tokenA := answer(t, e, guest(nil))
	_, tokenB := answer(t, e, guest(map[string]any{"name": "Binh"}))
	edit := map[string]any{"area": "Hacked"}
	for label, headers := range map[string][]string{"another's token": {"X-Guest-Token", tokenB}, "no identity": nil, "a member who is not them": asDuy, "the organizer": asLinh} {
		if status, _, _ := e.do(t, http.MethodPut, "/v1/responses/"+idA, edit, headers...); status != http.StatusForbidden {
			t.Errorf("%s: %d", label, status)
		}
	}
	_, unknown, _ := e.do(t, http.MethodPut, "/v1/responses/nope", edit)
	_, known, _ := e.do(t, http.MethodPut, "/v1/responses/"+idA, edit)
	if fmt.Sprint(errBody(unknown)) != fmt.Sprint(errBody(known)) {
		t.Errorf("a refusal tells known and unknown ids apart: %v / %v", unknown, known)
	}
	_, got, _ := e.do(t, http.MethodGet, "/v1/responses/"+idA, nil, asLinh...)
	if got["area"] != "District 3" {
		t.Errorf("a refused write changed the answer: %v", got["area"])
	}
	if status, _, _ := e.do(t, http.MethodPut, "/v1/responses/nope", edit, "X-Guest-Token", tokenA); status != http.StatusNotFound {
		t.Errorf("unknown id with an identity: %d", status)
	}
	status, out, _ := e.do(t, http.MethodPut, "/v1/responses/"+idA, map[string]any{"rsvp": "not_going"}, "X-Guest-Token", tokenA)
	if status != http.StatusOK || len(out["free_slots"].([]any)) != 0 || out["rsvp"] != "not_going" {
		t.Errorf("going to not going: %d %v", status, out)
	}
	if status, _, _ := e.do(t, http.MethodPut, "/v1/responses/"+idA, map[string]any{"nope": 1}, "X-Guest-Token", tokenA); status != http.StatusBadRequest {
		t.Errorf("unknown field on edit: %d", status)
	}
}

func errBody(out map[string]any) any {
	e, _ := out["error"].(map[string]any)
	return []any{e["code"], e["message"]}
}

func TestOnceTheTimeIsLockedTheVotesStayAndTheRestChanges(t *testing.T) {
	e := setup(t) // m-16 (study-0106) is locked at 2027-01-06T18:30
	locked := map[string]any{"invite_code": "study-0106", "name": "Khoa", "rsvp": "going"}
	voting := map[string]any{"invite_code": "study-0106", "name": "Khoa", "rsvp": "going", "free_slots": []string{"2027-01-06T18:30"}}
	if status, out, _ := e.do(t, http.MethodPost, "/v1/responses", voting); status != http.StatusConflict {
		t.Errorf("a vote after the lock: %d %v", status, out)
	} else if _, code := errCode(out); code != "SLOTS_CLOSED" {
		t.Errorf("code %s", code)
	}
	id, token := answer(t, e, locked)
	h := []string{"X-Guest-Token", token}
	if status, _, _ := e.do(t, http.MethodPut, "/v1/responses/"+id, map[string]any{"free_slots": []string{"2027-01-06T18:30"}}, h...); status != http.StatusConflict {
		t.Errorf("changing the votes: %d", status)
	}
	if status, _, _ := e.do(t, http.MethodPut, "/v1/responses/"+id, map[string]any{"rsvp": "not_going"}, h...); status != http.StatusOK {
		t.Errorf("rsvp after the lock: %d", status)
	}
	if status, _, _ := e.do(t, http.MethodPut, "/v1/responses/"+id, map[string]any{"free_slots": []string{}, "area": "Q1"}, h...); status != http.StatusOK {
		t.Errorf("the stored votes sent back: %d", status)
	}
	_, got, _ := e.do(t, http.MethodGet, "/v1/responses/"+id, nil, asAn...)
	if got["area"] != "Q1" || len(got["free_slots"].([]any)) != 0 {
		t.Errorf("stored: %v", got)
	}
}

func TestAMemberAnswersOnceThroughTheirSession(t *testing.T) {
	e := setup(t)
	status, out, _ := e.do(t, http.MethodPost, "/v1/responses", guest(nil), asDuy...)
	if status != http.StatusCreated || out["member"] != "m-chi" || out["personal_token"] != nil {
		t.Fatalf("member answer: %d %v", status, out)
	}
	status, out, _ = e.do(t, http.MethodPost, "/v1/responses", guest(nil), asDuy...)
	if _, code := errCode(out); status != http.StatusConflict || code != "ALREADY_ANSWERED" {
		t.Errorf("second answer: %d %v", status, out)
	}
	_, read, _ := e.do(t, http.MethodGet, "/v1/invites/tet-tea", nil, asDuy...)
	if read["me"].(map[string]any)["response"] == nil {
		t.Error("the member's answer is not found by session")
	}
	mine := read["me"].(map[string]any)["response"].(map[string]any)["id"].(string)
	if status, _, _ := e.do(t, http.MethodPut, "/v1/responses/"+mine, map[string]any{"area": "Q7"}, asDuy...); status != http.StatusOK {
		t.Errorf("a member edits their own: %d", status)
	}
	status, out, _ = e.do(t, http.MethodPost, "/v1/responses", guest(nil), asAdmin...)
	if status != http.StatusCreated || out["member"] != "m-minh" {
		t.Errorf("an Admin answering through the invite: %d %v", status, out)
	}
	if status, _, _ := e.do(t, http.MethodPost, "/v1/responses", map[string]any{"meetup": "m-15", "name": "x"}, asDuy...); status != http.StatusForbidden {
		t.Errorf("a member posting through the generic route: %d", status)
	}
}

func TestTheTwentyFirstSessionlessAnswerIsRefused(t *testing.T) {
	e := setup(t)
	ip := []string{"X-Forwarded-For", "203.0.113.50"}
	for i := 1; i <= 21; i++ {
		status, _, hdr := e.do(t, http.MethodPost, "/v1/responses", guest(nil), ip...)
		switch {
		case i <= 20 && status != http.StatusCreated:
			t.Fatalf("answer %d: %d", i, status)
		case i == 21 && (status != http.StatusTooManyRequests || hdr.Get("Retry-After") == ""):
			t.Fatalf("answer 21: %d", status)
		}
	}
	if status, _, _ := e.do(t, http.MethodPost, "/v1/responses", guest(nil), append(ip, asDuy...)...); status != http.StatusCreated {
		t.Errorf("a member is limited as a visitor: %d", status)
	}
}

func TestTwoGuestsAnsweringTogetherAreBothStored(t *testing.T) {
	e := setup(t)
	var wg sync.WaitGroup
	statuses := make([]int, 2)
	for i := range statuses {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body, _ := json.Marshal(guest(map[string]any{"name": fmt.Sprintf("G%d", i)}))
			req := httptest.NewRequest(http.MethodPost, "/v1/responses", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			e.h.ServeHTTP(rec, req)
			statuses[i] = rec.Code
		}()
	}
	wg.Wait()
	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM responses WHERE meetup = 'm-15' AND name LIKE 'G_'`).Scan(&n); err != nil || n != 2 || statuses[0] != 201 || statuses[1] != 201 {
		t.Errorf("rows %d err %v statuses %v", n, err, statuses)
	}
}

func TestTheReminderChoiceIsAPairAndItsContactIsPrivate(t *testing.T) {
	e := setup(t)
	id, token := answer(t, e, guest(nil))
	h := []string{"X-Guest-Token", token}
	if status, out, _ := e.do(t, http.MethodPut, "/v1/responses/"+id, map[string]any{"reminder_channel": "email"}, h...); status != http.StatusUnprocessableEntity {
		t.Errorf("channel without contact: %d", status)
	} else if field, code := errCode(out); field != "reminder_contact" || code != "REQUIRED" {
		t.Errorf("%s %s", field, code)
	}
	status, out, _ := e.do(t, http.MethodPut, "/v1/responses/"+id, map[string]any{"reminder_channel": "email", "reminder_contact": " tuan@example.com "}, h...)
	if status != http.StatusOK || out["reminder_contact"] != "tuan@example.com" || out["reminder_channel"] != "email" {
		t.Fatalf("saved: %d %v", status, out)
	}
	_, read, _ := e.do(t, http.MethodGet, "/v1/invites/tet-tea", nil, h...)
	if read["me"].(map[string]any)["response"].(map[string]any)["reminder_contact"] != "tuan@example.com" {
		t.Error("the owner does not see their own contact")
	}
	if _, got, _ := e.do(t, http.MethodGet, "/v1/responses/"+id, nil, asLinh...); got["reminder_contact"] != "tuan@example.com" {
		t.Errorf("the organizer does not see it: %v", got)
	}
	if _, got, _ := e.do(t, http.MethodGet, "/v1/responses/"+id, nil, asAdmin...); got["reminder_contact"] != "tuan@example.com" {
		t.Errorf("the Admin does not see it: %v", got)
	}
	if status, _, _ := e.do(t, http.MethodGet, "/v1/responses/"+id, nil, asAn...); status != http.StatusNotFound {
		t.Errorf("another organizer reads the answer: %d", status)
	}
	if status, _, _ := e.do(t, http.MethodGet, "/v1/responses/"+id, nil); status != http.StatusUnauthorized {
		t.Errorf("anonymous read: %d", status)
	}
	_, list, _ := e.do(t, http.MethodGet, "/v1/responses?meetup=m-15&limit=100", nil, asLinh...)
	found := false
	for _, it := range list["items"].([]any) {
		if it.(map[string]any)["id"] == id {
			found = it.(map[string]any)["reminder_contact"] == "tuan@example.com"
		}
	}
	if !found {
		t.Error("the organizer's list lacks the contact")
	}
	if status, out, _ := e.do(t, http.MethodGet, "/v1/responses?sort=reminder_contact", nil, asLinh...); status != http.StatusUnprocessableEntity {
		t.Errorf("sorting by the contact: %d %v", status, out)
	}
	_, list, _ = e.do(t, http.MethodGet, "/v1/responses?limit=100", nil, asDuy...)
	for _, it := range list["items"].([]any) {
		row := it.(map[string]any)
		if _, has := row["reminder_contact"]; row["id"] == id || has {
			t.Errorf("another member's list holds the answer or a contact: %v", row)
		}
	}
	status, out, _ = e.do(t, http.MethodPut, "/v1/responses/"+id, map[string]any{"reminder_channel": nil}, h...)
	if _, has := out["reminder_contact"]; status != http.StatusOK || has || out["reminder_channel"] != nil {
		t.Errorf("clearing the channel: %d %v", status, out)
	}
}

func TestTheReminderScheduleIsTheLockedTimeMinusADayAndAnHour(t *testing.T) {
	e := setup(t)
	status, out, _ := e.do(t, http.MethodGet, "/v1/meetups/m-14/reminders", nil, asLinh...)
	entries, _ := out["entries"].([]any)
	if status != http.StatusOK || out["state"] != "scheduled" || len(entries) != 2 {
		t.Fatalf("schedule: %d %v", status, out)
	}
	day, hour := entries[0].(map[string]any), entries[1].(map[string]any)
	if day["key"] != "day_before" || day["at"] != "2026-12-29T15:00" || hour["key"] != "hour_before" || hour["at"] != "2026-12-30T14:00" {
		t.Errorf("times: %v", entries)
	}
	if day["by_email"].(float64)+day["by_zalo"].(float64) != 5 || len(out["due"].([]any)) != 5 || day["by_zalo"].(float64) < 1 {
		t.Errorf("counts: %v due %v", day, out["due"])
	}
	for _, name := range out["due"].([]any) {
		if name == "Duy Hoang" {
			t.Error("someone not going is due a reminder")
		}
	}
	_, waiting, _ := e.do(t, http.MethodGet, "/v1/meetups/m-15/reminders", nil, asLinh...)
	if waiting["state"] != "waiting" || len(waiting["entries"].([]any)) != 0 || len(waiting["due"].([]any)) != 0 {
		t.Errorf("waiting: %v", waiting)
	}
	for label, c := range map[string]struct {
		path    string
		headers []string
		want    int
	}{
		"anonymous":                   {"/v1/meetups/m-14/reminders", nil, http.StatusUnauthorized},
		"a participant who is not it": {"/v1/meetups/m-14/reminders", asAn, http.StatusForbidden},
		"a stranger":                  {"/v1/meetups/m-15/reminders", asDuy, http.StatusNotFound},
		"an unknown meetup":           {"/v1/meetups/nope/reminders", asLinh, http.StatusNotFound},
		"an Admin":                    {"/v1/meetups/m-14/reminders", asAdmin, http.StatusOK},
	} {
		if status, _, _ := e.do(t, http.MethodGet, c.path, nil, c.headers...); status != c.want {
			t.Errorf("%s: %d, want %d", label, status, c.want)
		}
	}
	for slot, want := range map[string]string{"2027-01-01T00:30": "2026-12-31T00:30"} {
		if got, err := invites.Before(slot, 24*time.Hour); err != nil || got != want {
			t.Errorf("%s a day before: %q %v", slot, got, err)
		}
	}
}
