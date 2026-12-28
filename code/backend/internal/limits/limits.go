// Package limits holds the rate limits the SRS sets for routes that take a
// write with no session. Each route builds its own limiter, so one route's
// traffic never spends another's allowance. A route behind a session is never
// limited.
package limits

import (
	"time"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/ratelimit"
)

// SignUp is 10 an hour from one address (AUTH-001).
func SignUp() *ratelimit.Limiter { return ratelimit.New(10, time.Hour) }

// SignIn is 10 a minute from one caller: the 11th answers 429 (AUTH-002).
func SignIn() *ratelimit.Limiter { return ratelimit.New(10, time.Minute) }

// PublicWrite is 20 an hour from one address, for any other write a visitor
// makes with no session: a guest's survey answer, a guest's drink order
// (DATA-005).
func PublicWrite() *ratelimit.Limiter { return ratelimit.New(20, time.Hour) }
