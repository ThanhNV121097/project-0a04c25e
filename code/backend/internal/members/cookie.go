package members

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strings"
	"time"
)

// CookieName is the session cookie; its value is 32 random bytes, base64url.
const CookieName = "chot_session"

// SessionTTL is fixed from sign-in: a session is never extended.
const SessionTTL = 30 * 24 * time.Hour

// newToken returns the cookie's value and the session row id for it. Only the
// id is stored, so a copy of the table cannot be replayed as a cookie.
func newToken() (value, id string, err error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", "", err
	}
	value = base64.RawURLEncoding.EncodeToString(b[:])
	return value, sessionID(value), nil
}

func sessionID(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

// cookieID is the session row id of the request's cookie, or "" without one.
func cookieID(r *http.Request) string {
	c, err := r.Cookie(CookieName)
	if err != nil || c.Value == "" {
		return ""
	}
	return sessionID(c.Value)
}

// secure is true when the request came over https: TLS itself, or the LAST
// X-Forwarded-Proto entry (the one the edge appended). A local http run must
// still sign in, so Secure is never unconditional.
func secure(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	parts := strings.Split(r.Header.Get("X-Forwarded-Proto"), ",")
	return strings.EqualFold(strings.TrimSpace(parts[len(parts)-1]), "https")
}

func setCookie(w http.ResponseWriter, r *http.Request, value string) {
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: value, Path: "/", MaxAge: int(SessionTTL / time.Second),
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: secure(r),
	})
}

// clearCookie repeats the attributes with Max-Age=0, so the browser drops it.
func clearCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: secure(r),
	})
}

// noStore marks every auth answer uncacheable, success and failure.
func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
