package members

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
)

// serve is the accounts API as main mounts it, with the generic collection
// routes stood in for by a 418, so a test can tell a request went on to them.
func serve(svc *Service) http.Handler {
	mux := http.NewServeMux()
	svc.Register(mux)
	generic := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) }
	mux.HandleFunc("GET /v1/{collection}", generic)
	mux.HandleFunc("GET /v1/{collection}/{id}", generic)
	mux.HandleFunc("PUT /v1/{collection}/{id}", generic)
	return apikit.RequestID(svc.Guard(mux))
}

func send(h http.Handler, method, target, body string, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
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
	Code    string
	Message string
	Details []struct{ Field, Code string }
}

func problemOf(t *testing.T, rec *httptest.ResponseRecorder) problem {
	t.Helper()
	var out struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
			Details []struct {
				Field string `json:"field"`
				Code  string `json:"code"`
			} `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("not the error envelope: %v: %s", err, rec.Body.String())
	}
	p := problem{Code: out.Error.Code, Message: out.Error.Message}
	for _, d := range out.Error.Details {
		p.Details = append(p.Details, struct{ Field, Code string }{d.Field, d.Code})
	}
	return p
}

// unreachable is a pool whose database refuses every connection.
func unreachable(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), "postgres://nobody:nothing@127.0.0.1:1/none?sslmode=disable&connect_timeout=2")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestSignUpRefusesWhatTheContractDoesNot(t *testing.T) {
	long := func(n int) string { return strings.Repeat("a", n) }
	cases := []struct {
		name    string
		body    string
		headers []string
		status  int
		code    string
		field   string
		detail  string
		mention string
	}{
		{"wrong content type", `{"name":"A","email":"a@example.com","password":"password123"}`, []string{"Content-Type", "text/plain"}, 400, "MALFORMED_REQUEST", "", "", ""},
		{"a role in the body", `{"name":"A","email":"a@example.com","password":"password123","role":"admin"}`, nil, 400, "MALFORMED_REQUEST", "role", "UNKNOWN_FIELD", ""},
		{"malformed email", `{"name":"A","email":"not-an-email","password":"password123"}`, nil, 422, "VALIDATION_FAILED", "email", "INVALID_FORMAT", ""},
		{"a display name is not an address", `{"name":"A","email":"A <a@example.com>","password":"password123"}`, nil, 422, "VALIDATION_FAILED", "email", "INVALID_FORMAT", ""},
		{"empty name", `{"name":"  ","email":"ok@example.com","password":"password123"}`, nil, 422, "VALIDATION_FAILED", "name", "REQUIRED", ""},
		{"short password", `{"name":"A","email":"ok@example.com","password":"short7x"}`, nil, 422, "VALIDATION_FAILED", "password", "TOO_SHORT", ""},
		{"password over 72 bytes", `{"name":"A","email":"ok@example.com","password":"` + long(73) + `"}`, nil, 422, "VALIDATION_FAILED", "password", "TOO_LONG", ""},
		{"name of 81", `{"name":"` + long(81) + `","email":"ok@example.com","password":"password123"}`, nil, 422, "VALIDATION_FAILED", "name", "TOO_LONG", "80"},
		{"name of 80 and a space", `{"name":"` + long(80) + ` ","email":"ok@example.com","password":"password123"}`, nil, 422, "VALIDATION_FAILED", "name", "TOO_LONG", "80"},
		{"email of 121", `{"name":"A","email":"` + long(121-len("@example.com")) + `@example.com","password":"password123"}`, nil, 422, "VALIDATION_FAILED", "email", "TOO_LONG", "120"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := send(serve(New(nil)), http.MethodPost, "/v1/accounts", c.body, c.headers...)
			if rec.Code != c.status {
				t.Fatalf("status %d, want %d: %s", rec.Code, c.status, rec.Body)
			}
			p := problemOf(t, rec)
			if p.Code != c.code {
				t.Fatalf("code %s, want %s", p.Code, c.code)
			}
			if c.field != "" && (len(p.Details) == 0 || p.Details[0].Field != c.field || p.Details[0].Code != c.detail) {
				t.Fatalf("details %+v, want %s %s", p.Details, c.field, c.detail)
			}
			if c.mention != "" && !strings.Contains(p.Message, c.mention) {
				t.Fatalf("message %q does not name the limit %s", p.Message, c.mention)
			}
			if rec.Header().Get("Set-Cookie") != "" {
				t.Fatal("a refused sign-up set a cookie")
			}
			if rec.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("an auth answer must be no-store")
			}
		})
	}
}

func TestTheLimitsOfAValidSignUpAreAccepted(t *testing.T) {
	in := signUpBody{Name: strings.Repeat("n", maxName), Email: strings.Repeat("e", maxEmail-len("@example.com")) + "@example.com", Password: "password123"}
	if d := checkSignUp(&in); len(d) != 0 {
		t.Fatalf("80-character name and 120-character email refused: %+v", d)
	}
}

func TestSignInRefusesBlankAndUndefinedFields(t *testing.T) {
	h := serve(New(nil))
	rec := send(h, http.MethodPost, "/v1/sessions", `{"email":"a@example.com","password":""}`)
	if p := problemOf(t, rec); rec.Code != 422 || len(p.Details) == 0 || p.Details[0].Field != "password" || p.Details[0].Code != "REQUIRED" {
		t.Fatalf("blank password: %d %+v", rec.Code, p)
	}
	rec = send(h, http.MethodPost, "/v1/sessions", `{"email":"a@example.com","password":"password123","remember":true}`)
	if p := problemOf(t, rec); rec.Code != 400 || p.Details[0].Field != "remember" || p.Details[0].Code != "UNKNOWN_FIELD" {
		t.Fatalf("undefined field: %d %+v", rec.Code, p)
	}
}

func TestTheEleventhSignInAttemptIsRateLimited(t *testing.T) {
	h := serve(New(nil))
	for i := 1; i <= 11; i++ {
		// A body that is refused before the database still counts: every attempt does.
		rec := send(h, http.MethodPost, "/v1/sessions", `{"email":"a@example.com","password":"x"}`, "Content-Type", "text/plain")
		want := http.StatusBadRequest
		if i == 11 {
			want = http.StatusTooManyRequests
		}
		if rec.Code != want {
			t.Fatalf("attempt %d answered %d, want %d", i, rec.Code, want)
		}
		if i == 11 && rec.Header().Get("Retry-After") == "" {
			t.Fatal("the 429 has no Retry-After")
		}
	}
}

func TestCurrentSessionWithoutACookieIs401EvenWithForgedHeaders(t *testing.T) {
	rec := send(serve(New(nil)), http.MethodGet, "/v1/sessions/current", "", "X-Member-Id", "m-minh", "X-Role", "admin")
	if rec.Code != http.StatusUnauthorized || problemOf(t, rec).Code != "UNAUTHENTICATED" {
		t.Fatalf("got %d: %s", rec.Code, rec.Body)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("the session answer must be no-store")
	}
}

func TestSignOutWithoutASessionIs204AndClearsTheCookie(t *testing.T) {
	h := serve(New(nil))
	for i := 0; i < 2; i++ {
		rec := send(h, http.MethodDelete, "/v1/sessions/current", "")
		if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
			t.Fatalf("send %d: %d %q", i+1, rec.Code, rec.Body)
		}
		if c := rec.Header().Get("Set-Cookie"); !strings.Contains(c, CookieName+"=") || !strings.Contains(c, "Max-Age=0") {
			t.Fatalf("the cookie was not cleared: %q", c)
		}
	}
}

func TestTheCookieIsSecureOnlyOverHTTPS(t *testing.T) {
	cases := []struct {
		proto string
		want  bool
	}{{"", false}, {"http", false}, {"https", true}, {"http, https", true}, {"https, http", false}}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if c.proto != "" {
			req.Header.Set("X-Forwarded-Proto", c.proto)
		}
		setCookie(rec, req, "value")
		cookies := (&http.Response{Header: rec.Header()}).Cookies()
		if len(cookies) != 1 {
			t.Fatalf("%q: %d cookies", c.proto, len(cookies))
		}
		k := cookies[0]
		if k.Secure != c.want || !k.HttpOnly || k.SameSite != http.SameSiteLaxMode || k.Path != "/" || k.MaxAge != 30*24*3600 {
			t.Fatalf("%q: %+v", c.proto, k)
		}
	}
}

func TestOnlyTheHashOfTheCookieIsTheSessionID(t *testing.T) {
	value, id, err := newToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(value) != 43 || len(id) != 64 || id == value || sessionID(value) != id {
		t.Fatalf("value %q id %q", value, id)
	}
}

func TestADownDatabaseIs503AndSignsNobodyIn(t *testing.T) {
	h := serve(New(unreachable(t)))
	for _, c := range []struct{ target, body string }{
		{"/v1/accounts", `{"name":"A","email":"a@example.com","password":"password123"}`},
		{"/v1/sessions", `{"email":"a@example.com","password":"password123"}`},
	} {
		rec := send(h, http.MethodPost, c.target, c.body)
		if rec.Code != http.StatusServiceUnavailable || problemOf(t, rec).Code != "UNAVAILABLE" {
			t.Fatalf("%s: %d %s", c.target, rec.Code, rec.Body)
		}
		if rec.Header().Get("Set-Cookie") != "" {
			t.Fatalf("%s set a cookie", c.target)
		}
		if strings.Contains(rec.Body.String(), "127.0.0.1") {
			t.Fatalf("%s leaked the host: %s", c.target, rec.Body)
		}
	}
}

func TestGuardMarksMemberAnswersAndLeavesOtherRoutesAlone(t *testing.T) {
	h := serve(New(nil))
	rec := send(h, http.MethodGet, "/v1/members/m-linh", "")
	if rec.Code != http.StatusTeapot || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Vary") != "Cookie" {
		t.Fatalf("members read: %d %v", rec.Code, rec.Header())
	}
	if rec := send(h, http.MethodGet, "/v1/venues", ""); rec.Header().Get("Cache-Control") != "" {
		t.Fatalf("another collection was marked no-store: %v", rec.Header())
	}
	// A look-alike prefix is not the members collection.
	if rec := send(h, http.MethodGet, "/v1/members-extra", ""); rec.Header().Get("Cache-Control") != "" {
		t.Fatalf("a look-alike path was marked: %v", rec.Header())
	}
	// No session: the write goes on to the generic handler, which answers 401.
	if rec := send(h, http.MethodPut, "/v1/members/m-linh", `{"name":"x"}`); rec.Code != http.StatusTeapot {
		t.Fatalf("an anonymous write was handled here: %d", rec.Code)
	}
}

func TestOwnWriteRules(t *testing.T) {
	long := func(n int) string { return strings.Repeat("9", n) }
	cases := []struct {
		name   string
		body   string
		status int
		field  string
		code   string
	}{
		{"a role", `{"role":"admin"}`, 422, "role", "UNKNOWN_FIELD"},
		{"a password hash", `{"password_hash":"x"}`, 422, "password_hash", "UNKNOWN_FIELD"},
		{"a changed email", `{"email":"other@example.com"}`, 403, "email", "NOT_ALLOWED_VALUE"},
		{"a changed joined", `{"joined":"2020-01-01"}`, 403, "joined", "NOT_ALLOWED_VALUE"},
		{"another id", `{"id":"m-2"}`, 422, "id", "NOT_ALLOWED_VALUE"},
		{"an empty name", `{"name":""}`, 422, "name", "REQUIRED"},
		{"a name of 81", `{"name":"` + strings.Repeat("n", 81) + `"}`, 422, "name", "TOO_LONG"},
		{"a name that is a number", `{"name":5}`, 422, "name", "INVALID_TYPE"},
		{"an unknown channel", `{"reminder_channel":"sms"}`, 422, "reminder_channel", "NOT_ALLOWED_VALUE"},
		{"letters in the number", `{"account_no":"12a34"}`, 422, "account_no", "INVALID_FORMAT"},
		{"20 digits", `{"account_no":"` + long(20) + `"}`, 422, "account_no", "TOO_LONG"},
		{"a script as the avatar", `{"avatar":"javascript:alert(1)"}`, 422, "avatar", "INVALID_FORMAT"},
		{"the stored email and joined, sent back whole", `{"email":"a@example.com","joined":"2026-01-01","id":"m-1","created_at":"x","updated_at":"y","_source":"assumed"}`, 0, "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var body map[string]json.RawMessage
			if err := json.Unmarshal([]byte(c.body), &body); err != nil {
				t.Fatal(err)
			}
			m := memberRow{ID: "m-1", Name: "A", Email: "a@example.com", Joined: "2026-01-01", ReminderChannel: "email"}
			err := apply(context.Background(), nil, &m, "m-1", body)
			if c.status == 0 {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			var e *apikit.Error
			if !errors.As(err, &e) || e.Status != c.status || e.Details[0].Field != c.field || e.Details[0].Code != c.code {
				t.Fatalf("got %v, want %d %s %s", err, c.status, c.field, c.code)
			}
		})
	}
}

func TestOwnWriteMergesOnlyWhatWasSent(t *testing.T) {
	var body map[string]json.RawMessage
	if err := json.Unmarshal([]byte(`{"name":" Linh N. ","reminder_channel":"zalo","account_no":"0123456789","account_name":null}`), &body); err != nil {
		t.Fatal(err)
	}
	holder := "Linh Nguyen"
	m := memberRow{ID: "m-1", Name: "Linh Nguyen", Email: "a@example.com", ReminderChannel: "email", AccountName: &holder}
	if err := apply(context.Background(), nil, &m, "m-1", body); err != nil {
		t.Fatal(err)
	}
	if m.Name != "Linh N." || m.ReminderChannel != "zalo" || m.AccountNo == nil || *m.AccountNo != "0123456789" || m.AccountName != nil || m.Email != "a@example.com" {
		t.Fatalf("%+v", m)
	}
}
