package overview

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
)

// Platform is the answer of GET /v1/admin/overview: every figure is
// platform-wide.
type Platform struct {
	Meetups           int64            `json:"meetups"`
	Members           int64            `json:"members"`
	ActiveOrganizers  int64            `json:"active_organizers"`
	Responses         int64            `json:"responses"`
	Orders            int64            `json:"orders"`
	MoneySplit        int64            `json:"money_split"`
	CollectedPercent  int              `json:"collected_percent"`
	Outstanding       int64            `json:"outstanding"`
	MeetupsPerMonth   []MonthCount     `json:"meetups_per_month"`
	MeetupsByStage    map[string]int   `json:"meetups_by_stage"`
	BusiestOrganizers []BusyOrganizer  `json:"busiest_organizers"`
}

// MonthCount is how many meetups are dated in a month.
type MonthCount struct {
	Month string `json:"month"`
	Count int64  `json:"count"`
}

// BusyOrganizer is an organizer and how many meetups they organise.
type BusyOrganizer struct {
	Member  string `json:"member"`
	Name    string `json:"name"`
	Meetups int64  `json:"meetups"`
}

// activeDays is how far back an organizer's meetup keeps them "active".
const activeDays = 30

func (s *Service) platformFigures(ctx context.Context, now time.Time) (*Platform, error) {
	tx, err := s.snapshot(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	out := &Platform{}
	// Active: organises a meetup dated in the last 30 days or later, or made
	// one in the last 30 days.
	since := now.AddDate(0, 0, -activeDays)
	if err := tx.QueryRow(ctx, `
SELECT (SELECT count(*) FROM meetups), (SELECT count(*) FROM members),
       (SELECT count(*) FROM responses), (SELECT count(*) FROM orders),
       (SELECT count(DISTINCT organizer) FROM meetups WHERE date >= $1 OR created_at >= $2)`,
		bizclock.Day(since), since).Scan(&out.Meetups, &out.Members, &out.Responses, &out.Orders, &out.ActiveOrganizers); err != nil {
		return nil, err
	}
	if err := tx.QueryRow(ctx, `
SELECT COALESCE(sum(GREATEST(0, bill_total + bill_shipping - bill_discount + bill_tip))
                FILTER (WHERE paid_by IS NOT NULL OR status IN ('split', 'settled')), 0)::bigint
FROM meetups`).Scan(&out.MoneySplit); err != nil {
		return nil, err
	}
	var all, paid int64
	if err := tx.QueryRow(ctx, `
SELECT COALESCE(sum(amount), 0)::bigint, COALESCE(sum(amount) FILTER (WHERE status = 'paid'), 0)::bigint
FROM payments`).Scan(&all, &paid); err != nil {
		return nil, err
	}
	out.CollectedPercent = percent(paid, all)
	out.Outstanding = all - paid

	if out.MeetupsPerMonth, err = meetupsPerMonth(ctx, tx); err != nil {
		return nil, err
	}
	if out.MeetupsByStage, err = stageCounts(ctx, tx, `SELECT status, count(*)::int FROM meetups GROUP BY status`); err != nil {
		return nil, err
	}
	if out.BusiestOrganizers, err = busiestOrganizers(ctx, tx); err != nil {
		return nil, err
	}
	return out, nil
}

// meetupsPerMonth is the latest twelve months that hold a meetup, oldest first.
func meetupsPerMonth(ctx context.Context, tx pgx.Tx) ([]MonthCount, error) {
	rows, err := tx.Query(ctx, `
SELECT month, n FROM (
  SELECT left(date, 7) AS month, count(*) AS n FROM meetups GROUP BY 1 ORDER BY 1 DESC LIMIT 12
) t ORDER BY month`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []MonthCount{}
	for rows.Next() {
		var c MonthCount
		if err := rows.Scan(&c.Month, &c.Count); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// busiestOrganizers is the top five by meetups, ties by name.
func busiestOrganizers(ctx context.Context, tx pgx.Tx) ([]BusyOrganizer, error) {
	rows, err := tx.Query(ctx, `
SELECT mem.id, mem.name, count(*) AS n
FROM meetups m JOIN members mem ON mem.id = m.organizer
GROUP BY mem.id, mem.name
ORDER BY n DESC, mem.name, mem.id
LIMIT 5`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []BusyOrganizer{}
	for rows.Next() {
		var b BusyOrganizer
		if err := rows.Scan(&b.Member, &b.Name, &b.Meetups); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}
