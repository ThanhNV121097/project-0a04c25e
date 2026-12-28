package habits

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// scopeSQL is the caller's meetups: the ones they organise plus the ones they
// answered. $1 is the session's member id, the only identity input of any query.
const scopeSQL = `SELECT id FROM meetups WHERE organizer = $1 UNION SELECT meetup FROM responses WHERE member = $1`

const (
	facts = `
SELECT m.id, m.status, m.venue, v.name, m.chosen_slot, m.paid_by, pm.name
FROM meetups m
LEFT JOIN venues v ON v.id = m.venue
LEFT JOIN members pm ON pm.id = m.paid_by
WHERE m.id IN (` + scopeSQL + `)`

	freeHours = `
SELECT substr(f.slot, 12, 2)::int AS hour, count(*)
FROM responses r
CROSS JOIN LATERAL unnest(r.free_slots) AS f(slot)
WHERE r.meetup IN (` + scopeSQL + `)
  AND f.slot ~ '^\d{4}-\d{2}-\d{2}T([01]\d|2[0-3]):\d{2}$'
GROUP BY 1`

	cups = `
SELECT o.item, mi.name, sum(o.qty)::bigint
FROM orders o
JOIN menu_items mi ON mi.id = o.item
WHERE o.meetup IN (` + scopeSQL + `)
GROUP BY o.item, mi.name`

	debts = `
SELECT p.member, min(COALESCE(mem.name, p.name)),
       COALESCE(sum(p.amount) FILTER (WHERE p.status = 'unpaid' AND (m.organizer = $1 OR m.paid_by = $1)), 0)::bigint
FROM payments p
JOIN meetups m ON m.id = p.meetup
LEFT JOIN members mem ON mem.id = p.member
WHERE p.meetup IN (` + scopeSQL + `)
GROUP BY p.member, CASE WHEN p.member IS NULL THEN lower(p.name) END`

	historyCount = `SELECT count(*) FROM meetups m WHERE m.id IN (` + scopeSQL + `)`

	historyHead = `
SELECT m.id, m.date, m.name, v.name, pm.name,
       CASE WHEN m.paid_by IS NOT NULL
            THEN GREATEST(0, m.bill_total + m.bill_shipping - m.bill_discount + m.bill_tip) END AS total,
       m.status
FROM meetups m
LEFT JOIN venues v ON v.id = m.venue
LEFT JOIN members pm ON pm.id = m.paid_by
WHERE m.id IN (` + scopeSQL + `)
ORDER BY `
	historyTail = ` LIMIT $2 OFFSET $3`
)

// historyOrder is the whole-statement registry: a request's sort picks one of
// these, and no request value is ever part of the SQL text. A NULL total sorts
// as the lowest value, so the NULLS clause is explicit in both directions.
var historyOrder = map[string]string{
	"date":   historyHead + `m.date ASC, m.id ASC` + historyTail,
	"-date":  historyHead + `m.date DESC, m.id ASC` + historyTail,
	"name":   historyHead + `lower(m.name) ASC, m.id ASC` + historyTail,
	"-name":  historyHead + `lower(m.name) DESC, m.id ASC` + historyTail,
	"total":  historyHead + `total ASC NULLS FIRST, m.id ASC` + historyTail,
	"-total": historyHead + `total DESC NULLS LAST, m.id ASC` + historyTail,
}

// Store reads the figures.
type Store struct{ pool *pgxpool.Pool }

// NewStore returns a Store over pool.
func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

// readOnly runs fn in one REPEATABLE READ READ ONLY transaction, so every
// figure of one answer describes one instant.
func (s *Store) readOnly(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Stats works out the caller's figures.
func (s *Store) Stats(ctx context.Context, member string) (Stats, error) {
	var (
		meetups []MeetupFact
		hours   []HourCount
		drinks  []Drink
		owed    []Debt
	)
	err := s.readOnly(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, facts, member)
		if err != nil {
			return fmt.Errorf("meetup facts: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var m MeetupFact
			if err := rows.Scan(&m.ID, &m.Status, &m.Venue, &m.VenueName, &m.ChosenSlot, &m.PaidBy, &m.PaidByName); err != nil {
				return fmt.Errorf("scan meetup fact: %w", err)
			}
			meetups = append(meetups, m)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("meetup facts: %w", err)
		}
		rows.Close()

		if rows, err = tx.Query(ctx, freeHours, member); err != nil {
			return fmt.Errorf("free hours: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var h HourCount
			if err := rows.Scan(&h.Hour, &h.N); err != nil {
				return fmt.Errorf("scan free hour: %w", err)
			}
			hours = append(hours, h)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("free hours: %w", err)
		}
		rows.Close()

		if rows, err = tx.Query(ctx, cups, member); err != nil {
			return fmt.Errorf("drinks: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var d Drink
			if err := rows.Scan(&d.Item, &d.Name, &d.Orders); err != nil {
				return fmt.Errorf("scan drink: %w", err)
			}
			drinks = append(drinks, d)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("drinks: %w", err)
		}
		rows.Close()

		if rows, err = tx.Query(ctx, debts, member); err != nil {
			return fmt.Errorf("debts: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var d Debt
			if err := rows.Scan(&d.Member, &d.Name, &d.Owes); err != nil {
				return fmt.Errorf("scan debt: %w", err)
			}
			owed = append(owed, d)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("debts: %w", err)
		}
		return nil
	})
	if err != nil {
		return Stats{}, err
	}
	return Fold(meetups, hours, drinks, owed), nil
}

// HistoryRow is one line of the meetup history. Total is the grand total of a
// saved split and nil otherwise.
type HistoryRow struct {
	ID         string  `json:"id"`
	Date       string  `json:"date"`
	Name       string  `json:"name"`
	VenueName  *string `json:"venue_name"`
	PaidByName *string `json:"paid_by_name"`
	Total      *int64  `json:"total"`
	Status     string  `json:"status"`
}

// HistoryPage is the project's list envelope.
type HistoryPage struct {
	Items []HistoryRow `json:"items"`
	Total int64        `json:"total"`
	Page  int64        `json:"page"`
	Limit int64        `json:"limit"`
}

// HistoryQuery is a validated page request; Sort is a key of historyOrder.
type HistoryQuery struct {
	Page, Limit int64
	Sort        string
}

// History returns one page of the caller's meetups. A page past the last is an
// empty list with the real total.
func (s *Store) History(ctx context.Context, member string, q HistoryQuery) (HistoryPage, error) {
	page := HistoryPage{Items: []HistoryRow{}, Page: q.Page, Limit: q.Limit}
	err := s.readOnly(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, historyCount, member).Scan(&page.Total); err != nil {
			return fmt.Errorf("history count: %w", err)
		}
		rows, err := tx.Query(ctx, historyOrder[q.Sort], member, q.Limit, (q.Page-1)*q.Limit)
		if err != nil {
			return fmt.Errorf("history page: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var r HistoryRow
			if err := rows.Scan(&r.ID, &r.Date, &r.Name, &r.VenueName, &r.PaidByName, &r.Total, &r.Status); err != nil {
				return fmt.Errorf("scan history row: %w", err)
			}
			page.Items = append(page.Items, r)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("history page: %w", err)
		}
		return nil
	})
	if err != nil {
		return HistoryPage{}, err
	}
	return page, nil
}
