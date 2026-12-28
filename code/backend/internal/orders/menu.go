package orders

import (
	"context"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
)

// MenuItem is a drink on a café's menu as the browser sees it.
type MenuItem struct {
	ID        string `json:"id"`
	Venue     string `json:"venue"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	PriceM    int64  `json:"price_m"`
	PriceL    *int64 `json:"price_l"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type menuIn struct {
	Venue  *string `json:"venue"`
	Name   *string `json:"name"`
	Kind   *string `json:"kind"`
	PriceM *int64  `json:"price_m"`
	PriceL *int64  `json:"price_l"`
}

func priceOK(p int64) bool { return p >= 1 && p <= maxMenuPrice }

// addMenuItem is the organizer's "Add to menu": only for a café they added
// themselves and only while they organise a meetup that uses it. An Admin goes
// on to the registry, which also takes a price of 0.
func (s *Service) addMenuItem(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	c, err := s.identify(r)
	if err != nil {
		failed(w, r, err)
		return
	}
	switch {
	case !c.signedIn():
		apikit.Write(w, r, apikit.Unauthenticated())
		return
	case c.admin():
		s.generic.Fallback("create", "menu_items", w, r)
		return
	}
	var in menuIn
	if e := jsonBody(w, r, &in); e != nil {
		apikit.Write(w, r, e)
		return
	}
	venue := str(in.Venue, "")
	if venue == "" {
		apikit.Write(w, r, invalid(detail("venue", "REQUIRED", "Required.")))
		return
	}
	var createdBy *string
	if err := s.pool.QueryRow(ctx, `SELECT created_by FROM venues WHERE id = $1`, venue).Scan(&createdBy); err != nil {
		failed(w, r, err)
		return
	}
	var uses bool
	if err := s.pool.QueryRow(ctx, `
SELECT EXISTS (SELECT 1 FROM meetups WHERE organizer = $1 AND (venue = $2 OR $2 = ANY(venue_options)))`, c.MemberID, venue).Scan(&uses); err != nil {
		failed(w, r, err)
		return
	}
	if createdBy == nil || *createdBy != c.MemberID || !uses {
		apikit.Write(w, r, errDenied("You can add drinks only to a café you added."))
		return
	}
	name, kind := str(in.Name, ""), str(in.Kind, defaultKind)
	var d []apikit.Detail
	switch n := utf8.RuneCountInString(name); {
	case n == 0:
		d = append(d, detail("name", "REQUIRED", "Enter the drink's name."))
	case n > maxMenuName:
		d = append(d, detail("name", "TOO_LONG", "At most 80 characters."))
	}
	if !oneOf(kinds, kind) {
		d = append(d, detail("kind", "NOT_ALLOWED_VALUE", "Choose coffee, tea, milk_tea or other."))
	}
	switch {
	case in.PriceM == nil:
		d = append(d, detail("price_m", "REQUIRED", "Enter the size M price."))
	case !priceOK(*in.PriceM):
		d = append(d, detail("price_m", "OUT_OF_RANGE", "From 1 to 9999999."))
	}
	if in.PriceL != nil && !priceOK(*in.PriceL) {
		d = append(d, detail("price_l", "OUT_OF_RANGE", "From 1 to 9999999."))
	}
	if len(d) > 0 {
		apikit.Write(w, r, invalid(d...))
		return
	}
	var item MenuItem
	var created, updated time.Time
	if err := s.pool.QueryRow(ctx, `
INSERT INTO menu_items (position, venue, name, kind, price_m, price_l)
VALUES ((SELECT COALESCE(max(position), -1) + 1 FROM menu_items WHERE venue = $1), $1, $2, $3, $4, $5)
RETURNING id, venue, name, kind, price_m, price_l, created_at, updated_at`, venue, name, kind, *in.PriceM, in.PriceL).
		Scan(&item.ID, &item.Venue, &item.Name, &item.Kind, &item.PriceM, &item.PriceL, &created, &updated); err != nil {
		failed(w, r, err)
		return
	}
	item.CreatedAt, item.UpdatedAt = wire(created), wire(updated)
	w.Header().Set("Location", "/v1/menu_items/"+item.ID)
	apikit.JSON(w, http.StatusCreated, item)
}
