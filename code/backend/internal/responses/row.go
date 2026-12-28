package responses

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
)

// columns are the fields of an answer this package reads, in Scan order.
const columns = `id, meetup, member, name, rsvp, free_slots, area, budget, favourites, allergies, reminder_channel, reminder_contact, token_hash, created_at, updated_at`

// Row is one stored answer.
type Row struct {
	ID, Meetup string
	Member     *string
	Name, RSVP string
	FreeSlots  []string
	Area       string
	Budget     *int64
	Favourites string
	Allergies  string
	Channel    *string
	Contact    *string
	TokenHash  *string
	Created    time.Time
	Updated    time.Time
}

func (r *Row) scan(row pgx.Row) error {
	return row.Scan(&r.ID, &r.Meetup, &r.Member, &r.Name, &r.RSVP, &r.FreeSlots, &r.Area, &r.Budget, &r.Favourites,
		&r.Allergies, &r.Channel, &r.Contact, &r.TokenHash, &r.Created, &r.Updated)
}

// Wire is the answer as the API sends it (the contract's Response). The contact
// key is present only when the caller may read it and there is one; the token
// hash is never sent.
func (r *Row) Wire(contact bool) map[string]any {
	free := r.FreeSlots
	if free == nil {
		free = []string{}
	}
	out := map[string]any{
		"id": r.ID, "meetup": r.Meetup, "member": r.Member, "name": r.Name, "rsvp": r.RSVP,
		"free_slots": free, "area": r.Area, "budget": r.Budget, "favourites": r.Favourites,
		"allergies": r.Allergies, "reminder_channel": r.Channel,
		"created_at": r.Created.In(bizclock.Zone()).Format(time.RFC3339),
		"updated_at": r.Updated.In(bizclock.Zone()).Format(time.RFC3339),
	}
	if contact && r.Contact != nil {
		out["reminder_contact"] = *r.Contact
	}
	return out
}

// Querier is a pool or a transaction.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// FindOwn is the caller's own answer in a meetup: the one a guest's token names,
// else the one a signed-in member gave. nil, nil when there is none. A token
// that names nothing is not an error, and a token never falls back to a session.
func FindOwn(ctx context.Context, q Querier, meetup, token, member string) (*Row, error) {
	var row pgx.Row
	switch {
	case token != "":
		row = q.QueryRow(ctx, `SELECT `+columns+` FROM responses WHERE token_hash = $1 AND meetup = $2`, HashToken(token), meetup)
	case member != "":
		row = q.QueryRow(ctx, `SELECT `+columns+` FROM responses WHERE meetup = $1 AND member = $2`, meetup, member)
	default:
		return nil, nil //nolint:nilnil // no caller identity is a normal answer, not a failure
	}
	var r Row
	err := r.scan(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil //nolint:nilnil // nothing answered yet is a normal answer, not a failure
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}
