package overview

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
)

// siteTables is the part of the data story's tables (project ERD §3.2, §3.4,
// §3.6–3.9) these queries read, made in a schema of the test's own so the test
// does not depend on which story's migration lands first.
const siteTables = `
CREATE TABLE members (id text PRIMARY KEY, name text NOT NULL, role text NOT NULL DEFAULT 'organizer');
CREATE TABLE venues (id text PRIMARY KEY, name text NOT NULL);
CREATE TABLE meetups (
    id text PRIMARY KEY, name text NOT NULL, status text NOT NULL DEFAULT 'surveying',
    organizer text NOT NULL REFERENCES members (id), venue text REFERENCES venues (id),
    slots text[] NOT NULL DEFAULT '{}', chosen_slot text, date text NOT NULL, invite_code text NOT NULL,
    invited integer NOT NULL DEFAULT 0, bill_total bigint NOT NULL DEFAULT 0, bill_shipping bigint NOT NULL DEFAULT 0,
    bill_discount bigint NOT NULL DEFAULT 0, bill_tip bigint NOT NULL DEFAULT 0,
    paid_by text REFERENCES members (id), created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE responses (id text PRIMARY KEY, meetup text NOT NULL REFERENCES meetups (id), rsvp text NOT NULL DEFAULT 'pending');
CREATE TABLE orders (id text PRIMARY KEY, meetup text NOT NULL REFERENCES meetups (id));
CREATE TABLE payments (
    id text PRIMARY KEY, meetup text NOT NULL REFERENCES meetups (id), name text NOT NULL,
    amount bigint NOT NULL, status text NOT NULL DEFAULT 'unpaid'
);
`

// today is 28/12/2026 at the business, while the UTC date is still the 27th.
var today = time.Date(2026, 12, 28, 0, 30, 0, 0, bizclock.Zone())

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
	schema := "overview_" + hex.EncodeToString(b[:])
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
	if _, err := pool.Exec(ctx, siteTables); err != nil {
		t.Fatal(err)
	}
	return pool
}

// fixture is the service over a fresh schema: a request names its caller in
// X-Test-Member and the role is read from members, as the real lookup does.
func fixture(t *testing.T) (*pgxpool.Pool, http.Handler) {
	t.Helper()
	pool := testPool(t)
	svc := New(pool, func(r *http.Request) (Caller, error) {
		id := r.Header.Get("X-Test-Member")
		if id == "" {
			return Caller{}, nil
		}
		var role string
		if err := pool.QueryRow(r.Context(), `SELECT role FROM members WHERE id = $1`, id).Scan(&role); err != nil {
			return Caller{}, err
		}
		return Caller{MemberID: id, Role: role}, nil
	})
	svc.now = func() time.Time { return today }
	mux := http.NewServeMux()
	svc.Register(mux)
	return pool, mux
}

func exec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
}

func meetup(t *testing.T, pool *pgxpool.Pool, id, org, status, date string, invited int, paidBy *string, bill ...int64) {
	t.Helper()
	b := append(bill, 0, 0, 0, 0)
	exec(t, pool, `INSERT INTO meetups (id, name, organizer, status, date, invite_code, invited, slots, paid_by, bill_total, bill_shipping, bill_discount, bill_tip)
VALUES ($1, $2, $3, $4, $5, $1, $6, ARRAY[$5 || 'T15:00'], $7, $8, $9, $10, $11)`,
		id, "Meetup "+id, org, status, date, invited, paidBy, b[0], b[1], b[2], b[3])
}

func ptr(s string) *string { return &s }

func fetch(h http.Handler, path, member string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if member != "" {
		req.Header.Set("X-Test-Member", member)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func figures(t *testing.T, h http.Handler, member string) Figures {
	t.Helper()
	rec := fetch(h, "/v1/overview", member)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: %d %s", member, rec.Code, rec.Body)
	}
	var out Figures
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func platform(t *testing.T, h http.Handler) Platform {
	t.Helper()
	rec := fetch(h, "/v1/admin/overview", "adm")
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var out Platform
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// twoOrganizers seeds Organizer A (four meetups), Organizer B (four, one with a
// 900.000 bill nobody has paid) and an admin.
func twoOrganizers(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	exec(t, pool, `INSERT INTO members (id, name, role) VALUES ('a', 'Organizer A', 'organizer'), ('b', 'Organizer B', 'organizer'), ('adm', 'Admin', 'admin')`)
	meetup(t, pool, "m1", "a", "surveying", "2026-12-30", 5, nil)
	meetup(t, pool, "m2", "a", "ordering", "2027-01-04", 0, nil)
	meetup(t, pool, "m3", "a", "settled", "2026-10-03", 0, ptr("a"), 250000)
	meetup(t, pool, "m4", "a", "split", "2026-11-20", 0, ptr("a"), 300000, 20000, 10000, 5000)
	exec(t, pool, `INSERT INTO responses (id, meetup, rsvp) VALUES ('r1','m1','going'),('r2','m1','going'),('r3','m1','going'),('r4','m1','not_going')`)
	exec(t, pool, `INSERT INTO payments (id, meetup, name, amount, status) VALUES
('p1','m4','Chi',100000,'unpaid'),('p2','m4','Nam',100000,'unpaid'),('p3','m4','An',115000,'paid')`)
	meetup(t, pool, "b1", "b", "surveying", "2026-12-29", 0, nil)
	meetup(t, pool, "b2", "b", "surveying", "2026-12-30", 0, nil)
	meetup(t, pool, "b3", "b", "surveying", "2026-12-31", 0, nil)
	meetup(t, pool, "b4", "b", "split", "2026-11-20", 0, ptr("b"), 900000)
	exec(t, pool, `INSERT INTO payments (id, meetup, name, amount, status) VALUES ('p4','b4','Zed',900000,'unpaid')`)
	exec(t, pool, `INSERT INTO orders (id, meetup) VALUES ('o1','m1'),('o2','m1'),('o3','b1')`)
}

func TestOrganizerFiguresAreTheirOwnMeetupsOnly(t *testing.T) {
	pool, h := fixture(t)
	twoOrganizers(t, pool)
	got := figures(t, h, "a")

	if got.Upcoming.Count != 2 || got.Upcoming.Next == nil || *got.Upcoming.Next != (NextRef{ID: "m1", Name: "Meetup m1", Date: "2026-12-30"}) {
		t.Errorf("upcoming %+v", got.Upcoming)
	}
	// m1 and m2 and m4 are unsettled: 4 answers over N = 5 + 0 + 0.
	if got.Answers != (Answers{Answered: 4, InvitedN: 5, Percent: 80}) {
		t.Errorf("answers %+v", got.Answers)
	}
	if got.TotalToSplit != 565000 || got.StillToCollect != 200000 {
		t.Errorf("money %d, still %d (B's 900.000 must not count)", got.TotalToSplit, got.StillToCollect)
	}
	if got.NotPaid.Count != 2 || !reflect.DeepEqual(got.NotPaid.Names, []string{"Chi", "Nam"}) {
		t.Errorf("not paid %+v", got.NotPaid)
	}
	if want := []Spend{{"2026-10", 250000}, {"2026-11", 315000}}; !reflect.DeepEqual(got.Spending, want) {
		t.Errorf("spending %+v", got.Spending)
	}
	n := got.NextMeetup
	if n == nil || n.ID != "m1" || n.Time != "15:00" || n.ChosenSlot != nil || n.VenueName != nil ||
		n.Going != 3 || n.NotGoing != 1 || n.NoAnswer != 1 || n.InvitedN != 5 || n.InviteCode != "m1" {
		t.Errorf("next meetup %+v", n)
	}
	var ids []string
	for _, p := range got.InProgress {
		ids = append(ids, p.ID)
	}
	if !reflect.DeepEqual(ids, []string{"m4", "m1", "m2", "m3"}) {
		t.Errorf("in progress %v: unsettled by day, then the latest settled", ids)
	}
	if want := map[string]int{"surveying": 1, "locked": 0, "ordering": 1, "split": 1, "settled": 1}; !reflect.DeepEqual(got.StageCounts, want) {
		t.Errorf("stage counts %v", got.StageCounts)
	}

	other := figures(t, h, "b")
	if other.Upcoming.Count != 3 || other.TotalToSplit != 900000 || other.NotPaid.Count != 1 || other.NotPaid.Names[0] != "Zed" {
		t.Errorf("B's own figures: %+v", other)
	}
}

func TestAnAdminsOverviewIsTheirOwnMeetupsToo(t *testing.T) {
	pool, h := fixture(t)
	twoOrganizers(t, pool)
	if got := figures(t, h, "adm"); got.Upcoming.Count != 0 || got.TotalToSplit != 0 || got.NextMeetup != nil {
		t.Fatalf("an admin's / is not the platform: %+v", got)
	}
}

func TestTheVietnamDayDecidesWhatIsUpcomingAndFiveRowsShow(t *testing.T) {
	pool, h := fixture(t)
	exec(t, pool, `INSERT INTO members (id, name) VALUES ('c', 'C')`)
	meetup(t, pool, "yesterday", "c", "surveying", "2026-12-27", 0, nil)
	meetup(t, pool, "today", "c", "locked", "2026-12-28", 0, nil)
	for _, d := range []string{"29", "30", "31"} {
		meetup(t, pool, "d"+d, "c", "ordering", "2026-12-"+d, 0, nil)
	}
	meetup(t, pool, "jan", "c", "surveying", "2027-01-02", 0, nil)
	meetup(t, pool, "done", "c", "settled", "2026-09-01", 0, ptr("c"), 100000)
	got := figures(t, h, "c")

	if got.Upcoming.Count != 5 || got.Upcoming.Next.ID != "today" {
		t.Errorf("a meetup on the Vietnam day counts, yesterday's does not: %+v", got.Upcoming)
	}
	if len(got.InProgress) != 5 || got.InProgress[0].ID != "yesterday" {
		t.Errorf("seven unsettled meetups show five rows: %+v", got.InProgress)
	}
	if got.StageCounts["surveying"] != 2 || got.StageCounts["settled"] != 1 {
		t.Errorf("stage counts %v", got.StageCounts)
	}
}

func TestAnswersUseTheLargerOfInvitedAndResponsesAndNeverDivideByZero(t *testing.T) {
	pool, h := fixture(t)
	exec(t, pool, `INSERT INTO members (id, name) VALUES ('d', 'D'), ('e', 'E'), ('f', 'F')`)
	meetup(t, pool, "d1", "d", "surveying", "2026-12-30", 0, nil)
	exec(t, pool, `INSERT INTO responses (id, meetup, rsvp) VALUES ('x1','d1','going'),('x2','d1','pending')`)
	meetup(t, pool, "e1", "e", "surveying", "2026-12-30", 0, nil)
	meetup(t, pool, "f1", "f", "settled", "2026-12-01", 8, nil)
	exec(t, pool, `INSERT INTO responses (id, meetup, rsvp) VALUES ('x3','f1','going')`)

	if got := figures(t, h, "d").Answers; got != (Answers{Answered: 2, InvitedN: 2, Percent: 100}) {
		t.Errorf("0 invited and 2 responses: %+v", got)
	}
	if got := figures(t, h, "e").Answers; got != (Answers{}) {
		t.Errorf("0 invited and no responses: %+v", got)
	}
	if got := figures(t, h, "f").Answers; got != (Answers{}) {
		t.Errorf("a settled meetup is not counted: %+v", got)
	}
}

func TestAnOrganizerWithNothingGetsZerosAndEmptyListsNotNulls(t *testing.T) {
	pool, h := fixture(t)
	exec(t, pool, `INSERT INTO members (id, name) VALUES ('g', 'G')`)
	rec := fetch(h, "/v1/overview", "g")
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	for _, want := range []string{`"spending":[]`, `"in_progress":[]`, `"names":[]`, `"next_meetup":null`, `"next":null`, `"percent":0`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("missing %s in %s", want, rec.Body)
		}
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control %q", rec.Header().Get("Cache-Control"))
	}
}

func TestAChangeInTheDatabaseShowsOnTheNextRead(t *testing.T) {
	pool, h := fixture(t)
	twoOrganizers(t, pool)
	if figures(t, h, "a").NotPaid.Count != 2 {
		t.Fatal("setup")
	}
	exec(t, pool, `UPDATE payments SET status = 'paid' WHERE meetup = 'm4'`)
	got := figures(t, h, "a")
	if got.NotPaid.Count != 0 || len(got.NotPaid.Names) != 0 || got.StillToCollect != 0 {
		t.Fatalf("%+v", got)
	}
}

func TestPlatformFiguresAreWholePlatform(t *testing.T) {
	pool, h := fixture(t)
	twoOrganizers(t, pool)
	got := platform(t, h)

	if got.Meetups != 8 || got.Members != 3 || got.Responses != 4 || got.Orders != 3 || got.ActiveOrganizers != 2 {
		t.Errorf("totals %+v", got)
	}
	if got.MoneySplit != 1465000 || got.Outstanding != 1100000 || got.CollectedPercent != 9 {
		t.Errorf("money split %d, outstanding %d, collected %d%%", got.MoneySplit, got.Outstanding, got.CollectedPercent)
	}
	if want := []MonthCount{{"2026-10", 1}, {"2026-11", 2}, {"2026-12", 4}, {"2027-01", 1}}; !reflect.DeepEqual(got.MeetupsPerMonth, want) {
		t.Errorf("per month %+v", got.MeetupsPerMonth)
	}
	if want := map[string]int{"surveying": 4, "locked": 0, "ordering": 1, "split": 2, "settled": 1}; !reflect.DeepEqual(got.MeetupsByStage, want) {
		t.Errorf("by stage %v", got.MeetupsByStage)
	}
	if want := []BusyOrganizer{{"a", "Organizer A", 4}, {"b", "Organizer B", 4}}; !reflect.DeepEqual(got.BusiestOrganizers, want) {
		t.Errorf("busiest %+v", got.BusiestOrganizers)
	}
}

func TestCollectedIsAShareOfPaymentAmountsAndZeroWithNone(t *testing.T) {
	pool, h := fixture(t)
	exec(t, pool, `INSERT INTO members (id, name, role) VALUES ('adm', 'Admin', 'admin')`)
	if got := platform(t, h); got.CollectedPercent != 0 || got.Outstanding != 0 || got.Meetups != 0 ||
		got.MeetupsPerMonth == nil || got.BusiestOrganizers == nil || got.MeetupsByStage["settled"] != 0 {
		t.Fatalf("an empty platform: %+v", got)
	}
	exec(t, pool, `INSERT INTO members (id, name) VALUES ('a', 'A')`)
	meetup(t, pool, "m1", "a", "settled", "2026-12-01", 0, ptr("a"), 400000)
	exec(t, pool, `INSERT INTO payments (id, meetup, name, amount, status) VALUES ('p1','m1','X',300000,'paid'),('p2','m1','Y',100000,'unpaid')`)
	if got := platform(t, h); got.CollectedPercent != 75 || got.Outstanding != 100000 || got.MoneySplit != 400000 {
		t.Fatalf("%+v", got)
	}
}

func TestBusiestOrganizersAreTheTopFiveByMeetups(t *testing.T) {
	pool, h := fixture(t)
	exec(t, pool, `INSERT INTO members (id, name, role) VALUES ('adm', 'Admin', 'admin')`)
	for i, n := range []int{9, 7, 5, 3, 2, 1} {
		id := string(rune('p' + i))
		exec(t, pool, `INSERT INTO members (id, name) VALUES ($1, $2)`, id, "Org "+id)
		for j := 0; j < n; j++ {
			meetup(t, pool, id+hex.EncodeToString([]byte{byte(j)}), id, "surveying", "2026-12-30", 0, nil)
		}
	}
	var counts []int64
	for _, b := range platform(t, h).BusiestOrganizers {
		counts = append(counts, b.Meetups)
	}
	if !reflect.DeepEqual(counts, []int64{9, 7, 5, 3, 2}) {
		t.Fatalf("%v", counts)
	}
}

func TestAnOrganizerGets403AndNoFigures(t *testing.T) {
	pool, h := fixture(t)
	twoOrganizers(t, pool)
	rec := fetch(h, "/v1/admin/overview", "a")
	if rec.Code != http.StatusForbidden || strings.Contains(rec.Body.String(), "money_split") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := fetch(h, "/v1/admin/overview", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("no session: %d", rec.Code)
	}
}

func TestAFailedQueryIs500InternalWithNothingOfTheDatabaseInIt(t *testing.T) {
	pool, h := fixture(t)
	twoOrganizers(t, pool)
	exec(t, pool, `ALTER TABLE meetups RENAME TO meetups_away`)
	for _, c := range []struct{ path, member string }{{"/v1/overview", "a"}, {"/v1/admin/overview", "adm"}} {
		rec := fetch(h, c.path, c.member)
		body := rec.Body.String()
		if rec.Code != http.StatusInternalServerError || !strings.Contains(body, `"INTERNAL"`) || strings.Contains(body, "meetups") || strings.Contains(body, "relation") {
			t.Errorf("%s: %d %s", c.path, rec.Code, body)
		}
	}
}
