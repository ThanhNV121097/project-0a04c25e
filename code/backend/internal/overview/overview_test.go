package overview

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serve(who Identify) http.Handler {
	mux := http.NewServeMux()
	New(nil, who).Register(mux)
	return mux
}

func get(h http.Handler, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func as(id, role string) Identify {
	return func(*http.Request) (Caller, error) { return Caller{MemberID: id, Role: role}, nil }
}

func TestPercentRoundsAndNeverDividesByZero(t *testing.T) {
	for _, c := range []struct {
		n, of int64
		want  int
	}{{6, 8, 75}, {2, 2, 100}, {0, 0, 0}, {5, 0, 0}, {2, 3, 67}, {1, 3, 33}, {300, 400, 75}, {0, 400, 0}} {
		if got := percent(c.n, c.of); got != c.want {
			t.Errorf("percent(%d, %d) = %d, want %d", c.n, c.of, got, c.want)
		}
	}
}

func TestNoSessionIs401OnBothRoutes(t *testing.T) {
	h := serve(as("", ""))
	for _, path := range []string{"/v1/overview", "/v1/admin/overview"} {
		rec := get(h, path)
		if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), `"UNAUTHENTICATED"`) {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
			t.Errorf("%s: Content-Type %q", path, ct)
		}
	}
}

func TestAnOrganizerIsRefusedThePlatformFiguresOnTheServer(t *testing.T) {
	rec := get(serve(as("m-1", "organizer")), "/v1/admin/overview")
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `"PERMISSION_DENIED"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), "money_split") || strings.Contains(rec.Body.String(), "meetups") {
		t.Fatalf("a refusal carries figures: %s", rec.Body)
	}
}

func TestAFieldTheContractDoesNotDefineIsRefused(t *testing.T) {
	for _, path := range []string{"/v1/overview?member=m-2", "/v1/admin/overview?limit=3"} {
		rec := get(serve(as("m-1", "admin")), path)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"UNKNOWN_FIELD"`) {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body)
		}
	}
}

func TestASessionLookupThatFailsIs500NotAQuietAnonymous(t *testing.T) {
	rec := get(serve(func(*http.Request) (Caller, error) { return Caller{}, errors.New("boom") }), "/v1/overview")
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "boom") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}
