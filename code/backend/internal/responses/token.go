package responses

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"regexp"
)

// GuestHeader carries a guest's personal token.
const GuestHeader = "X-Guest-Token"

// tokenRe is the shape of a token the server can have made (24 random bytes,
// base64url, 32 characters); a longer allowance leaves room for a later length.
var tokenRe = regexp.MustCompile(`^[A-Za-z0-9_-]{20,64}$`)

// NewToken makes a guest's personal token (192 random bits) and the value that
// is stored for it. The token itself is never stored.
func NewToken() (token, hash string, err error) {
	var b [24]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", "", err
	}
	token = base64.RawURLEncoding.EncodeToString(b[:])
	return token, HashToken(token), nil
}

// HashToken is what responses.token_hash holds for a token.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// TokenOf is the request's guest token, or "" when the header is absent or is
// not shaped like a token (no error: such a caller is simply not a guest).
func TokenOf(r *http.Request) string {
	t := r.Header.Get(GuestHeader)
	if !tokenRe.MatchString(t) {
		return ""
	}
	return t
}

// sameHash compares two stored hashes without leaking where they differ.
func sameHash(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
