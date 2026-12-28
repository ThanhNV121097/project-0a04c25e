package orders

import (
	"context"
	"net/http"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
)

const meetupPlain = `SELECT id, organizer, status, venue, orders_locked FROM meetups WHERE id = $1`

// list answers the lines of one meetup to a person who takes part in it, then
// hands the paging, sorting and filtering to the registry. A caller with no
// session and no token is refused: what a meetup's people ordered is theirs.
func (s *Service) list(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	a, err := s.who(ctx, r)
	if err != nil {
		failed(w, r, err)
		return
	}
	if a.admin() {
		s.generic.Fallback("list", "orders", w, r)
		return
	}
	if !a.authenticate(w, r, false) {
		return
	}
	asked := r.URL.Query()["meetup"]
	if len(asked) != 1 || asked[0] == "" {
		apikit.Write(w, r, invalid(detail("meetup", "REQUIRED", "Name the meetup whose drinks you want.")))
		return
	}
	m, err := loadMeetup(ctx, s.pool, meetupPlain, asked[0])
	if err != nil {
		failed(w, r, err)
		return
	}
	if ok, err := a.takesPart(ctx, s.pool, m.ID, m.Organizer); err != nil || !ok {
		if err == nil {
			err = apikit.NotFound()
		}
		failed(w, r, err)
		return
	}
	s.generic.Fallback("list", "orders", w, r)
}

// one answers a single line to a person who takes part in its meetup.
func (s *Service) one(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	a, err := s.who(ctx, r)
	if err != nil {
		failed(w, r, err)
		return
	}
	if a.admin() {
		s.generic.Fallback("one", "orders", w, r)
		return
	}
	if !a.authenticate(w, r, false) {
		return
	}
	var meetup, organizer string
	err = s.pool.QueryRow(ctx, `SELECT m.id, m.organizer FROM orders o JOIN meetups m ON m.id = o.meetup WHERE o.id = $1`, r.PathValue("id")).
		Scan(&meetup, &organizer)
	if err != nil {
		failed(w, r, err)
		return
	}
	if ok, err := a.takesPart(ctx, s.pool, meetup, organizer); err != nil || !ok {
		if err == nil {
			err = apikit.NotFound()
		}
		failed(w, r, err)
		return
	}
	s.generic.Fallback("one", "orders", w, r)
}
