package members

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
)

// Identity is who a request's cookie says is asking. The zero Identity is an
// anonymous request; a role or member id sent by the client is never read.
type Identity struct {
	MemberID string
	Role     string // "organizer" or "admin"
}

// Admin reports whether the caller holds the Admin role.
func (i Identity) Admin() bool { return i.Role == "admin" }

// Identify resolves the session cookie to a member and their CURRENT role. No
// cookie, an unknown value or an expired row is the zero Identity and no error;
// a database failure is an error, never a quiet downgrade to anonymous.
func (s *Service) Identify(r *http.Request) (Identity, error) {
	id := cookieID(r)
	if id == "" {
		return Identity{}, nil
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	var who Identity
	err := s.pool.QueryRow(ctx, `
SELECT m.id, m.role FROM sessions s JOIN members m ON m.id = s.member
WHERE s.id = $1 AND s.expires_at > now()`, id).Scan(&who.MemberID, &who.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return Identity{}, nil
	}
	return who, err
}
