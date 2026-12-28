package orders

import (
	"bytes"
	"context"
	"io"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
)

// emptyObject accepts no body or {} and refuses anything else with 400.
func emptyObject(w http.ResponseWriter, r *http.Request) *apikit.Error {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, apikit.MaxBody))
	if err != nil {
		return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "The request body is too large.")
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	var none struct{}
	return jsonBody(w, r, &none)
}

// lock is the organizer's "Lock orders": final, there is no unlock. It takes
// FOR UPDATE on the meetup, which an order write (FOR NO KEY UPDATE) waits for,
// so an order that commits before the lock stands and one after is refused.
// Pressing it again answers 200 and changes nothing.
func (s *Service) lock(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	a, err := s.who(ctx, r)
	if err != nil {
		failed(w, r, err)
		return
	}
	if !a.authenticate(w, r, true) {
		return
	}
	if e := emptyObject(w, r); e != nil {
		apikit.Write(w, r, e)
		return
	}
	err = retry(func() error {
		return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			m, err := loadMeetup(ctx, tx, meetupForLock, r.PathValue("id"))
			if err != nil {
				return err
			}
			ok, err := a.takesPart(ctx, tx, m.ID, m.Organizer)
			switch {
			case err != nil:
				return err
			case !ok:
				return apikit.NotFound()
			case !a.admin() && (a.guest != nil || a.caller.MemberID != m.Organizer):
				return errDenied("Only the organizer can lock the orders.")
			case m.Venue == nil:
				return errNoVenue()
			case m.Locked:
				return nil
			}
			_, err = tx.Exec(ctx, `
UPDATE meetups SET orders_locked = true, status = CASE WHEN status = 'locked' THEN 'ordering' ELSE status END, updated_at = now()
WHERE id = $1`, m.ID)
			return err
		})
	})
	if err != nil {
		failed(w, r, err)
		return
	}
	s.generic.Fallback("one", "meetups", w, r)
}
