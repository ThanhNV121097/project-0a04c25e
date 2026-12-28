package orders

import (
	"context"
	"net/http"
	"sort"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
)

type personRow struct {
	PersonKey string  `json:"person_key"`
	Name      string  `json:"name"`
	Member    *string `json:"member"`
	Drinks    int     `json:"drinks"`
	Amount    int64   `json:"amount"`
}

type drinkRow struct {
	Item   string `json:"item"`
	Name   string `json:"name"`
	M      int    `json:"m"`
	L      int    `json:"l"`
	Qty    int    `json:"qty"`
	Amount int64  `json:"amount"`
}

type waitingRow struct {
	PersonKey string  `json:"person_key"`
	Name      string  `json:"name"`
	Member    *string `json:"member"`
}

// Summary is the figures and tables of the Drinks page.
type Summary struct {
	MeetupID      string       `json:"meetup_id"`
	OrdersLocked  bool         `json:"orders_locked"`
	Lines         int          `json:"lines"`
	DrinksOrdered int          `json:"drinks_ordered"`
	OrderTotal    int64        `json:"order_total"`
	Going         int          `json:"going"`
	PeopleOrdered int          `json:"people_ordered"`
	StillToOrder  []waitingRow `json:"still_to_order"`
	ByPerson      []personRow  `json:"by_person"`
	ByDrink       []drinkRow   `json:"by_drink"`
}

// personKey is the stable identity of a person in a split: the member, else the
// guest's answer, else the name a seeded line carries.
func personKey(member, response *string, name string) string {
	switch {
	case member != nil:
		return "member:" + *member
	case response != nil:
		return "response:" + *response
	}
	return "name:" + name
}

type goingPerson struct {
	Response string
	Member   *string
	Name     string
}

func (g goingPerson) key() string {
	r := g.Response
	return personKey(g.Member, &r, g.Name)
}

// summary computes every figure from the stored lines in one snapshot, so the
// total, both tables and the waiting list always agree. Totals are the lines'
// own amounts: a later menu price change never moves an old bill.
func (s *Service) summary(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	a, err := s.who(ctx, r)
	if err != nil {
		failed(w, r, err)
		return
	}
	if !a.authenticate(w, r, false) {
		return
	}
	var out Summary
	err = pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		m, err := loadMeetup(ctx, tx, meetupPlain, r.PathValue("id"))
		if err != nil {
			return err
		}
		if ok, err := a.takesPart(ctx, tx, m.ID, m.Organizer); err != nil || !ok {
			if err == nil {
				err = apikit.NotFound()
			}
			return err
		}
		out, err = compute(ctx, tx, m)
		return err
	})
	if err != nil {
		failed(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, out)
}

func compute(ctx context.Context, q querier, m meetupRow) (Summary, error) {
	out := Summary{MeetupID: m.ID, OrdersLocked: m.Locked, StillToOrder: []waitingRow{}, ByPerson: []personRow{}, ByDrink: []drinkRow{}}

	rows, err := q.Query(ctx, `
SELECT o.member, o.response, o.name, o.size, o.qty, o.amount, o.item, mi.name
FROM orders o JOIN menu_items mi ON mi.id = o.item
WHERE o.meetup = $1 ORDER BY o.position, o.id`, m.ID)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	people := map[string]*personRow{}
	drinks := map[string]*drinkRow{}
	for rows.Next() {
		var member, response *string
		var name, size, item, itemName string
		var qty int
		var amount int64
		if err := rows.Scan(&member, &response, &name, &size, &qty, &amount, &item, &itemName); err != nil {
			return out, err
		}
		out.Lines++
		out.DrinksOrdered += qty
		out.OrderTotal += amount
		key := personKey(member, response, name)
		p := people[key]
		if p == nil {
			p = &personRow{PersonKey: key, Name: name, Member: member}
			people[key] = p
		}
		p.Drinks += qty
		p.Amount += amount
		d := drinks[item]
		if d == nil {
			d = &drinkRow{Item: item, Name: itemName}
			drinks[item] = d
		}
		if size == "L" {
			d.L += qty
		} else {
			d.M += qty
		}
		d.Qty += qty
		d.Amount += amount
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	for _, p := range people {
		out.ByPerson = append(out.ByPerson, *p)
	}
	sort.Slice(out.ByPerson, func(i, j int) bool {
		x, y := out.ByPerson[i], out.ByPerson[j]
		if x.Amount != y.Amount {
			return x.Amount > y.Amount
		}
		if x.Name != y.Name {
			return x.Name < y.Name
		}
		return x.PersonKey < y.PersonKey
	})
	for _, d := range drinks {
		out.ByDrink = append(out.ByDrink, *d)
	}
	sort.Slice(out.ByDrink, func(i, j int) bool {
		x, y := out.ByDrink[i], out.ByDrink[j]
		if x.Qty != y.Qty {
			return x.Qty > y.Qty
		}
		if x.Name != y.Name {
			return x.Name < y.Name
		}
		return x.Item < y.Item
	})

	going, err := goingOf(ctx, q, m)
	if err != nil {
		return out, err
	}
	out.Going = len(going)
	for _, g := range going {
		_, byMember := lineKey(people, g.Member)
		_, byResponse := people["response:"+g.Response]
		_, byName := people["name:"+g.Name]
		if byMember || byResponse || byName {
			out.PeopleOrdered++
			continue
		}
		out.StillToOrder = append(out.StillToOrder, waitingRow{PersonKey: g.key(), Name: g.Name, Member: g.Member})
	}
	return out, nil
}

func lineKey(people map[string]*personRow, member *string) (*personRow, bool) {
	if member == nil {
		return nil, false
	}
	p, ok := people["member:"+*member]
	return p, ok
}

// goingOf is the people who answered Going, in the order they answered, and the
// organizer last when they have no answer of their own.
func goingOf(ctx context.Context, q querier, m meetupRow) ([]goingPerson, error) {
	rows, err := q.Query(ctx, `SELECT id, member, name FROM responses WHERE meetup = $1 AND rsvp = 'going' ORDER BY position, id`, m.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []goingPerson
	for rows.Next() {
		var g goingPerson
		if err := rows.Scan(&g.Response, &g.Member, &g.Name); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var name string
	err = q.QueryRow(ctx, `
SELECT mb.name FROM members mb
WHERE mb.id = $1 AND NOT EXISTS (SELECT 1 FROM responses r WHERE r.meetup = $2 AND r.member = $1)`, m.Organizer, m.ID).Scan(&name)
	switch {
	case err == nil:
		org := m.Organizer
		// The organizer has no answer, so no response key: member and name only.
		out = append(out, goingPerson{Member: &org, Name: name})
	case !isNoRows(err):
		return nil, err
	}
	return out, nil
}

func isNoRows(err error) bool { return err == pgx.ErrNoRows }
