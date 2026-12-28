package members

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
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/password"
	"github.com/ThanhNV121097/project-0a04c25e/backend/migrations"
)

// membersAndBanks is the part of the data story's tables (project ERD §3.1,
// §3.2) these queries touch, made in a schema of the test's own so the test does
// not depend on which story's migration lands first. The sessions table is the
// real migration.
const membersAndBanks = `
CREATE TABLE banks (
    id text PRIMARY KEY DEFAULT gen_random_uuid()::text, position integer NOT NULL DEFAULT 0, source text,
    created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
    name text NOT NULL, bin text NOT NULL UNIQUE
);
CREATE TABLE members (
    id text PRIMARY KEY DEFAULT gen_random_uuid()::text, position integer NOT NULL, source text,
    created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
    name text NOT NULL, email text NOT NULL, password_hash text,
    role text NOT NULL DEFAULT 'organizer' CONSTRAINT ck_members_role CHECK (role IN ('organizer', 'admin')),
    avatar text,
    reminder_channel text NOT NULL DEFAULT 'email' CONSTRAINT ck_members_reminder_channel CHECK (reminder_channel IN ('email', 'zalo')),
    bank_bin text CONSTRAINT fk_members_bank_bin REFERENCES banks (id) ON DELETE SET NULL,
    account_no text CONSTRAINT ck_members_account_no_format CHECK (account_no IS NULL OR account_no ~ '^[0-9]{1,24}$'),
    account_name text, joined text NOT NULL
);
CREATE UNIQUE INDEX uq_members_email ON members (lower(email));
`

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
	schema := "members_" + hex.EncodeToString(b[:])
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
	up, err := fs.ReadFile(migrations.Files, "20261228000300_create_sessions.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, ddl := range []string{membersAndBanks, string(up)} {
		if _, err := pool.Exec(ctx, ddl); err != nil {
			t.Fatal(err)
		}
	}
	return pool
}

func cookieOf(rec *httptest.ResponseRecorder) string {
	for _, c := range (&http.Response{Header: rec.Header()}).Cookies() {
		if c.Name == CookieName && c.MaxAge > 0 {
			return c.Name + "=" + c.Value
		}
	}
	return ""
}

func member(t *testing.T, rec *httptest.ResponseRecorder) Self {
	t.Helper()
	var out struct {
		Member Self `json:"member"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("%v: %s", err, rec.Body)
	}
	return out.Member
}

func signUp(t *testing.T, h http.Handler, name, email string) (Self, string) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"name": name, "email": email, "password": "password123"})
	rec := send(h, http.MethodPost, "/v1/accounts", string(body))
	if rec.Code != http.StatusCreated {
		t.Fatalf("sign-up %s: %d %s", email, rec.Code, rec.Body)
	}
	return member(t, rec), cookieOf(rec)
}

func TestAccountsFromSignUpToSignOut(t *testing.T) {
	pool := testPool(t)
	h := serve(New(pool))

	body := `{"name":"Linh Nguyen","email":"Linh@Example.com","password":"password123"}`
	rec := send(h, http.MethodPost, "/v1/accounts", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("sign-up: %d %s", rec.Code, rec.Body)
	}
	self := member(t, rec)
	if self.Role != "organizer" || self.ReminderChannel != "email" || self.Email != "Linh@Example.com" {
		t.Fatalf("a new account is an Organizer with Email reminders: %+v", self)
	}
	if loc := rec.Header().Get("Location"); loc != "/v1/members/"+self.ID {
		t.Fatalf("Location %q", loc)
	}
	set := rec.Header().Get("Set-Cookie")
	if !strings.Contains(set, "HttpOnly") || !strings.Contains(set, "SameSite=Lax") || strings.Contains(set, "Secure") {
		t.Fatalf("cookie over http: %q", set)
	}
	cookie := cookieOf(rec)

	var hash, joined string
	if err := pool.QueryRow(context.Background(), `SELECT password_hash, joined FROM members WHERE id = $1`, self.ID).Scan(&hash, &joined); err != nil {
		t.Fatal(err)
	}
	if hash == "password123" || !password.Check(hash, "password123") || len(joined) != 10 {
		t.Fatalf("the password must be stored hashed: %q joined %q", hash, joined)
	}

	// The same address in another case is the same account.
	rec = send(h, http.MethodPost, "/v1/accounts", `{"name":"Someone Else","email":"LINH@example.COM","password":"password123"}`)
	if p := problemOf(t, rec); rec.Code != http.StatusConflict || p.Details[0].Code != "EMAIL_TAKEN" || rec.Header().Get("Set-Cookie") != "" {
		t.Fatalf("duplicate: %d %+v", rec.Code, p)
	}
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM members`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("members after a refused sign-up: %d %v", n, err)
	}

	rec = send(h, http.MethodGet, "/v1/sessions/current", "", "Cookie", cookie)
	if rec.Code != http.StatusOK || member(t, rec).ID != self.ID {
		t.Fatalf("current: %d %s", rec.Code, rec.Body)
	}

	// One neutral answer for a wrong password and an unknown email.
	wrong := send(h, http.MethodPost, "/v1/sessions", `{"email":"linh@example.com","password":"wrong-password"}`)
	unknown := send(h, http.MethodPost, "/v1/sessions", `{"email":"nobody@example.com","password":"wrong-password"}`)
	pw, pu := problemOf(t, wrong), problemOf(t, unknown)
	if wrong.Code != 401 || unknown.Code != 401 || pw.Code != "UNAUTHENTICATED" || pw.Message != pu.Message || pw.Message != neutral || len(pw.Details) != 0 || len(pu.Details) != 0 {
		t.Fatalf("wrong %d %+v, unknown %d %+v", wrong.Code, pw, unknown.Code, pu)
	}
	if wrong.Header().Get("Set-Cookie") != "" || unknown.Header().Get("Set-Cookie") != "" {
		t.Fatal("a refused sign-in set a cookie")
	}

	rec = send(h, http.MethodPost, "/v1/sessions", `{"email":" LINH@example.com ","password":"password123"}`)
	if rec.Code != http.StatusOK || member(t, rec).ID != self.ID || cookieOf(rec) == "" {
		t.Fatalf("sign-in: %d %s", rec.Code, rec.Body)
	}

	rec = send(h, http.MethodDelete, "/v1/sessions/current", "", "Cookie", cookie)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("sign-out: %d", rec.Code)
	}
	rec = send(h, http.MethodGet, "/v1/sessions/current", "", "Cookie", cookie)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("after sign-out the session endpoint answered %d", rec.Code)
	}
}

func TestAMemberWithNoPasswordCannotSignIn(t *testing.T) {
	pool := testPool(t)
	if _, err := pool.Exec(context.Background(), `INSERT INTO members (id, position, name, email, joined) VALUES ('m-x', 0, 'No Password', 'x@example.com', '2026-01-01')`); err != nil {
		t.Fatal(err)
	}
	rec := send(serve(New(pool)), http.MethodPost, "/v1/sessions", `{"email":"x@example.com","password":"password123"}`)
	if p := problemOf(t, rec); rec.Code != 401 || p.Message != neutral {
		t.Fatalf("%d %+v", rec.Code, p)
	}
}

func TestAnExpiredSessionIsNotASession(t *testing.T) {
	pool := testPool(t)
	h := serve(New(pool))
	self, cookie := signUp(t, h, "A", "a@example.com")
	if _, err := pool.Exec(context.Background(), `UPDATE sessions SET created_at = now() - interval '31 days', expires_at = now() - interval '1 day' WHERE member = $1`, self.ID); err != nil {
		t.Fatal(err)
	}
	if rec := send(h, http.MethodGet, "/v1/sessions/current", "", "Cookie", cookie); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expired: %d", rec.Code)
	}
	// The next sign-in purges it.
	send(h, http.MethodPost, "/v1/sessions", `{"email":"a@example.com","password":"password123"}`)
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM sessions WHERE expires_at < now()`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("expired rows left: %d %v", n, err)
	}
}

func TestAFailedQueryIs500NotUnavailable(t *testing.T) {
	pool := testPool(t)
	h := serve(New(pool))
	signUp(t, h, "A", "a@example.com")
	if _, err := pool.Exec(context.Background(), `ALTER TABLE sessions RENAME TO sessions_away`); err != nil {
		t.Fatal(err)
	}
	rec := send(h, http.MethodPost, "/v1/sessions", `{"email":"a@example.com","password":"password123"}`)
	if rec.Code != http.StatusInternalServerError || problemOf(t, rec).Code != "INTERNAL" || rec.Header().Get("Set-Cookie") != "" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), "sessions") {
		t.Fatalf("the answer names a table: %s", rec.Body)
	}
	// And the sign-up that cannot make its session leaves no account behind.
	rec = send(h, http.MethodPost, "/v1/accounts", `{"name":"B","email":"b@example.com","password":"password123"}`)
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM members WHERE lower(email) = 'b@example.com'`).Scan(&n); err != nil || rec.Code != 500 || n != 0 {
		t.Fatalf("partial account: %d members %d %v", rec.Code, n, err)
	}
}

func TestAMemberChangesOnlyTheirOwnRecord(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	h := serve(New(pool))
	linh, linhCookie := signUp(t, h, "Linh Nguyen", "linh@example.com")
	an, _ := signUp(t, h, "An Pham", "an@example.com")
	if _, err := pool.Exec(ctx, `INSERT INTO banks (id, name, bin) VALUES ('b-vcb', 'Vietcombank', '970436')`); err != nil {
		t.Fatal(err)
	}
	put := func(id, body string) *httptest.ResponseRecorder {
		return send(h, http.MethodPut, "/v1/members/"+id, body, "Cookie", linhCookie)
	}

	if rec := put(an.ID, `{"name":"Changed By Linh"}`); rec.Code != http.StatusForbidden || problemOf(t, rec).Code != "PERMISSION_DENIED" {
		t.Fatalf("another member's record: %d %s", rec.Code, rec.Body)
	}
	var name string
	if err := pool.QueryRow(ctx, `SELECT name FROM members WHERE id = $1`, an.ID).Scan(&name); err != nil || name != "An Pham" {
		t.Fatalf("the other record changed: %q %v", name, err)
	}
	if rec := put("m-missing", `{"name":"x"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("an unknown id: %d", rec.Code)
	}

	rec := put(linh.ID, `{"name":"Linh N.","reminder_channel":"zalo","bank_bin":"b-vcb","account_no":"0123456789","account_name":"Linh Nguyen"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("own write: %d %s", rec.Code, rec.Body)
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["name"] != "Linh N." || got["email"] != "linh@example.com" || got["account_no"] != "0123456789" || got["bank_bin"] != "b-vcb" || got["reminder_channel"] != "zalo" {
		t.Fatalf("the stored record: %v", got)
	}
	if !strings.HasSuffix(got["updated_at"].(string), "+07:00") {
		t.Fatalf("updated_at %v", got["updated_at"])
	}

	// The whole record sent back, as the page does, changes nothing it must not.
	whole, _ := json.Marshal(got)
	if rec := put(linh.ID, string(whole)); rec.Code != http.StatusOK {
		t.Fatalf("a loaded record sent back: %d %s", rec.Code, rec.Body)
	}

	for _, c := range []struct {
		body   string
		status int
		code   string
	}{
		{`{"email":"changed@example.com"}`, 403, "PERMISSION_DENIED"},
		{`{"role":"admin"}`, 422, "VALIDATION_FAILED"},
		{`{"bank_bin":"b-nope"}`, 422, "VALIDATION_FAILED"},
		{`{"account_no":"` + strings.Repeat("1", 20) + `"}`, 422, "VALIDATION_FAILED"},
	} {
		if rec := put(linh.ID, c.body); rec.Code != c.status || problemOf(t, rec).Code != c.code {
			t.Fatalf("%s: %d %s", c.body, rec.Code, rec.Body)
		}
	}

	rec = put(linh.ID, `{"bank_bin":null,"account_no":"","account_name":null}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("clearing: %d %s", rec.Code, rec.Body)
	}
	var bank, no *string
	if err := pool.QueryRow(ctx, `SELECT bank_bin, account_no FROM members WHERE id = $1`, linh.ID).Scan(&bank, &no); err != nil || bank != nil || no != nil {
		t.Fatalf("not cleared: %v %v %v", bank, no, err)
	}
	var role string
	if err := pool.QueryRow(ctx, `SELECT role FROM members WHERE id = $1`, linh.ID).Scan(&role); err != nil || role != "organizer" {
		t.Fatalf("role %q %v", role, err)
	}
}

func TestAnAdminAndAnAnonymousWriteGoOnToTheGenericHandler(t *testing.T) {
	pool := testPool(t)
	h := serve(New(pool))
	_, cookie := signUp(t, h, "Minh Tran", "admin@example.com")
	if _, err := pool.Exec(context.Background(), `UPDATE members SET role = 'admin'`); err != nil {
		t.Fatal(err)
	}
	if rec := send(h, http.MethodPut, "/v1/members/m-anyone", `{"name":"x"}`, "Cookie", cookie); rec.Code != http.StatusTeapot {
		t.Fatalf("an Admin's write was handled here: %d", rec.Code)
	}
	who, err := New(pool).Identify(httptest.NewRequest(http.MethodGet, "/", nil))
	if err != nil || who != (Identity{}) {
		t.Fatalf("no cookie: %+v %v", who, err)
	}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Cookie", cookie)
	if who, err = New(pool).Identify(req); err != nil || !who.Admin() || who.MemberID == "" {
		t.Fatalf("the Admin's cookie: %+v %v", who, err)
	}
}

func TestStartingAccounts(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	h := serve(New(pool))
	spec := Spec{Email: "ops-admin@example.com", Password: "first-password", Role: "admin", Name: "Admin"}

	if err := EnsureAccount(ctx, pool, spec); err != nil {
		t.Fatal(err)
	}
	rec := send(h, http.MethodPost, "/v1/sessions", `{"email":"ops-admin@example.com","password":"first-password"}`)
	if rec.Code != http.StatusOK || member(t, rec).Role != "admin" {
		t.Fatalf("the Admin cannot sign in: %d %s", rec.Code, rec.Body)
	}
	cookie := cookieOf(rec)

	// Run again with nothing changed: nobody is signed out.
	if err := EnsureAccount(ctx, pool, spec); err != nil {
		t.Fatal(err)
	}
	if rec := send(h, http.MethodGet, "/v1/sessions/current", "", "Cookie", cookie); rec.Code != http.StatusOK {
		t.Fatalf("a restart signed the Admin out: %d", rec.Code)
	}

	// A changed password replaces the hash, ends the sessions, and stays one account.
	spec.Password = "second-password"
	if err := EnsureAccount(ctx, pool, spec); err != nil {
		t.Fatal(err)
	}
	if rec := send(h, http.MethodGet, "/v1/sessions/current", "", "Cookie", cookie); rec.Code != http.StatusUnauthorized {
		t.Fatalf("the old session survived a password change: %d", rec.Code)
	}
	if rec := send(h, http.MethodPost, "/v1/sessions", `{"email":"ops-admin@example.com","password":"first-password"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("the old password still works: %d", rec.Code)
	}
	if rec := send(h, http.MethodPost, "/v1/sessions", `{"email":"ops-admin@example.com","password":"second-password"}`); rec.Code != http.StatusOK {
		t.Fatalf("the new password: %d", rec.Code)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM members WHERE lower(email) = 'ops-admin@example.com'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("accounts: %d %v", n, err)
	}

	// An existing organizer is promoted; nobody else is demoted.
	signUp(t, h, "Owner", "owner@example.com")
	if err := EnsureAccount(ctx, pool, Spec{Email: "OWNER@example.com", Password: "password123", Role: "admin", Name: "Admin"}); err != nil {
		t.Fatal(err)
	}
	var role, other string
	if err := pool.QueryRow(ctx, `SELECT role FROM members WHERE email = 'owner@example.com'`).Scan(&role); err != nil || role != "admin" {
		t.Fatalf("promoted: %q %v", role, err)
	}
	if err := pool.QueryRow(ctx, `SELECT role FROM members WHERE email = 'ops-admin@example.com'`).Scan(&other); err != nil || other != "admin" {
		t.Fatalf("the earlier Admin was demoted: %q %v", other, err)
	}
}

func TestStartingAccountsFromTheEnvironment(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	t.Setenv("ADMIN_EMAIL", "")
	t.Setenv("ADMIN_PASSWORD", "")
	if err := EnsureFromEnv(ctx, pool, "admin", "Admin", "ADMIN_EMAIL", "ADMIN_PASSWORD"); err != nil {
		t.Fatalf("an empty pair is skipped: %v", err)
	}
	t.Setenv("ADMIN_EMAIL", "not-an-email")
	t.Setenv("ADMIN_PASSWORD", "long-enough-1")
	if err := EnsureFromEnv(ctx, pool, "admin", "Admin", "ADMIN_EMAIL", "ADMIN_PASSWORD"); err == nil || !strings.Contains(err.Error(), "ADMIN_EMAIL") || strings.Contains(err.Error(), "not-an-email") {
		t.Fatalf("a bad email must stop the boot naming the variable only: %v", err)
	}
	t.Setenv("ADMIN_EMAIL", "ops@example.com")
	t.Setenv("ADMIN_PASSWORD", "short")
	if err := EnsureFromEnv(ctx, pool, "admin", "Admin", "ADMIN_EMAIL", "ADMIN_PASSWORD"); err == nil || !strings.Contains(err.Error(), "ADMIN_PASSWORD") || strings.Contains(err.Error(), "short") {
		t.Fatalf("a short password must stop the boot naming the variable: %v", err)
	}
	t.Setenv("ADMIN_PASSWORD", "long-enough-1")
	if err := EnsureFromEnv(ctx, pool, "admin", "Admin", "ADMIN_EMAIL", "ADMIN_PASSWORD"); err != nil {
		t.Fatal(err)
	}
	var role string
	if err := pool.QueryRow(ctx, `SELECT role FROM members WHERE email = 'ops@example.com'`).Scan(&role); err != nil || role != "admin" {
		t.Fatalf("%q %v", role, err)
	}
}
