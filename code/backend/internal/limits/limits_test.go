package limits

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPublicWriteRefusesTheTwentyFirstInAnHour(t *testing.T) {
	h := PublicWrite().Wrap(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusCreated) }))
	for i := 1; i <= 21; i++ {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/v1/orders", nil)
		req.RemoteAddr = "203.0.113.9:4000"
		h.ServeHTTP(rec, req)
		want := http.StatusCreated
		if i == 21 {
			want = http.StatusTooManyRequests
		}
		if rec.Code != want {
			t.Fatalf("request %d: got %d, want %d", i, rec.Code, want)
		}
	}
}
