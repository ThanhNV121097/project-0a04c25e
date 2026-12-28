package overview

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// Figures is the answer of GET /v1/overview. Money is whole VND, a month is
// "2026-10", a date "2026-12-30".
type Figures struct {
	Upcoming       Upcoming       `json:"upcoming"`
	Answers        Answers        `json:"answers"`
	TotalToSplit   int64          `json:"total_to_split"`
	StillToCollect int64          `json:"still_to_collect"`
	NotPaid        NotPaid        `json:"not_paid"`
	Spending       []Spend        `json:"spending"`
	NextMeetup     *NextMeetup    `json:"next_meetup"`
	InProgress     []Progress     `json:"in_progress"`
	StageCounts    map[string]int `json:"stage_counts"`
}

// Upcoming is how many meetups lie ahead and which one is first.
type Upcoming struct {
	Count int      `json:"count"`
	Next  *NextRef `json:"next"`
}

// NextRef names the first upcoming meetup.
type NextRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Date string `json:"date"`
}

// Answers is responses against the invited number N over unsettled meetups.
type Answers struct {
	Answered int64 `json:"answered"`
	InvitedN int64 `json:"invited_n"`
	Percent  int   `json:"percent"`
}

// NotPaid counts the unpaid shares and names who owes (at most ten names).
type NotPaid struct {
	Count int64    `json:"count"`
	Names []string `json:"names"`
}

// Spend is the grand totals of the saved splits dated in one month.
type Spend struct {
	Month  string `json:"month"`
	Amount int64  `json:"amount"`
}

// NextMeetup is the first upcoming meetup in detail.
type NextMeetup struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	InviteCode string  `json:"invite_code"`
	Date       string  `json:"date"`
	Time       string  `json:"time"`
	ChosenSlot *string `json:"chosen_slot"`
	VenueName  *string `json:"venue_name"`
	Going      int64   `json:"going"`
	NotGoing   int64   `json:"not_going"`
	NoAnswer   int64   `json:"no_answer"`
	InvitedN   int64   `json:"invited_n"`
}

// Progress is one row of "Meetups in progress".
type Progress struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

// inProgressMax is how many rows "Meetups in progress" shows.
const inProgressMax = 5

// A saved split is a meetup whose payer is set; its stage then reads split or
// settled. Either marks it, so a row written by hand with only one still counts.
// The grand total is bill_total + shipping - discount + tip, never below 0.

func (s *Service) organizerFigures(ctx context.Context, member, today string) (*Figures, error) {
	tx, err := s.snapshot(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	out := &Figures{Spending: []Spend{}, NotPaid: NotPaid{Names: []string{}}, InProgress: []Progress{}}
	if err := upcoming(ctx, tx, member, today, out); err != nil {
		return nil, err
	}
	if err := tx.QueryRow(ctx, `
SELECT COALESCE(sum(r.n), 0)::bigint, COALESCE(sum(GREATEST(m.invited::bigint, r.n)), 0)::bigint
FROM meetups m
CROSS JOIN LATERAL (SELECT count(*) AS n FROM responses x WHERE x.meetup = m.id) r
WHERE m.organizer = $1 AND m.status <> 'settled'`, member).Scan(&out.Answers.Answered, &out.Answers.InvitedN); err != nil {
		return nil, err
	}
	out.Answers.Percent = percent(out.Answers.Answered, out.Answers.InvitedN)

	if err := tx.QueryRow(ctx, `
SELECT COALESCE(sum(GREATEST(0, bill_total + bill_shipping - bill_discount + bill_tip)), 0)::bigint
FROM meetups
WHERE organizer = $1 AND (paid_by IS NOT NULL OR status IN ('split', 'settled'))`, member).Scan(&out.TotalToSplit); err != nil {
		return nil, err
	}
	if err := tx.QueryRow(ctx, `
SELECT COALESCE(sum(p.amount), 0)::bigint, count(*)
FROM payments p JOIN meetups m ON m.id = p.meetup
WHERE m.organizer = $1 AND (m.paid_by IS NOT NULL OR m.status IN ('split', 'settled')) AND p.status = 'unpaid'`,
		member).Scan(&out.StillToCollect, &out.NotPaid.Count); err != nil {
		return nil, err
	}
	if out.NotPaid.Count > 0 {
		if out.NotPaid.Names, err = unpaidNames(ctx, tx, member); err != nil {
			return nil, err
		}
	}
	if out.Spending, err = spending(ctx, tx, member); err != nil {
		return nil, err
	}
	if out.InProgress, err = inProgress(ctx, tx, member); err != nil {
		return nil, err
	}
	out.StageCounts, err = stageCounts(ctx, tx, `SELECT status, count(*)::int FROM meetups WHERE organizer = $1 GROUP BY status`, member)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// upcoming fills Upcoming and NextMeetup: meetups whose day is today or later
// at the business and that are not settled, the earliest first.
func upcoming(ctx context.Context, tx pgx.Tx, member, today string, out *Figures) error {
	var (
		count                  int
		id, name, date, slot   string
		code                   string
		chosen, venue          *string
		invited                int
	)
	err := tx.QueryRow(ctx, `
SELECT count(*) OVER ()::int, m.id, m.name, m.date, m.chosen_slot, COALESCE(m.chosen_slot, m.slots[1], ''),
       m.invite_code, m.invited, v.name
FROM meetups m LEFT JOIN venues v ON v.id = m.venue
WHERE m.organizer = $1 AND m.status <> 'settled' AND m.date >= $2
ORDER BY m.date, COALESCE(m.chosen_slot, m.slots[1], ''), m.id
LIMIT 1`, member, today).Scan(&count, &id, &name, &date, &chosen, &slot, &code, &invited, &venue)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var going, notGoing, answered int64
	if err := tx.QueryRow(ctx, `
SELECT count(*) FILTER (WHERE rsvp = 'going'), count(*) FILTER (WHERE rsvp = 'not_going'), count(*)
FROM responses WHERE meetup = $1`, id).Scan(&going, &notGoing, &answered); err != nil {
		return err
	}
	n := max(int64(invited), answered)
	clock := ""
	if len(slot) >= 16 {
		clock = slot[11:16]
	}
	out.Upcoming = Upcoming{Count: count, Next: &NextRef{ID: id, Name: name, Date: date}}
	out.NextMeetup = &NextMeetup{
		ID: id, Name: name, InviteCode: code, Date: date, Time: clock, ChosenSlot: chosen, VenueName: venue,
		Going: going, NotGoing: notGoing, NoAnswer: max(0, n-going-notGoing), InvitedN: n,
	}
	return nil
}

func unpaidNames(ctx context.Context, tx pgx.Tx, member string) ([]string, error) {
	rows, err := tx.Query(ctx, `
SELECT DISTINCT p.name
FROM payments p JOIN meetups m ON m.id = p.meetup
WHERE m.organizer = $1 AND (m.paid_by IS NOT NULL OR m.status IN ('split', 'settled')) AND p.status = 'unpaid'
ORDER BY p.name
LIMIT 10`, member)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

// spending is the latest twelve months that hold a saved split, oldest first,
// each month the grand totals of the meetups dated in it.
func spending(ctx context.Context, tx pgx.Tx, member string) ([]Spend, error) {
	rows, err := tx.Query(ctx, `
SELECT month, amount FROM (
  SELECT left(date, 7) AS month,
         sum(GREATEST(0, bill_total + bill_shipping - bill_discount + bill_tip))::bigint AS amount
  FROM meetups
  WHERE organizer = $1 AND (paid_by IS NOT NULL OR status IN ('split', 'settled'))
  GROUP BY 1 ORDER BY 1 DESC LIMIT 12
) t ORDER BY month`, member)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Spend{}
	for rows.Next() {
		var s Spend
		if err := rows.Scan(&s.Month, &s.Amount); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// inProgress is the unsettled meetups by nearest day first and, when there is
// room, the latest settled one.
func inProgress(ctx context.Context, tx pgx.Tx, member string) ([]Progress, error) {
	rows, err := tx.Query(ctx, `
SELECT id, name, status FROM (
  (SELECT id, name, status, 0 AS grp, date, COALESCE(chosen_slot, slots[1], '') AS slot
   FROM meetups WHERE organizer = $1 AND status <> 'settled' ORDER BY date, slot, id LIMIT 5)
  UNION ALL
  (SELECT id, name, status, 1, date, ''
   FROM meetups WHERE organizer = $1 AND status = 'settled' ORDER BY date DESC, id LIMIT 1)
) t ORDER BY grp, date, slot, id`, member)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Progress{}
	for rows.Next() && len(out) < inProgressMax {
		var p Progress
		if err := rows.Scan(&p.ID, &p.Name, &p.Status); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
