package invites

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
)

func isNoRows(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

// slotLayout is a LocalDateTime: Vietnam wall-clock text, no zone.
const slotLayout = "2006-01-02T15:04"

// Before returns the wall-clock text d earlier than slot. It goes through the
// business's clock, never through the server's zone, so 2027-01-01T00:30 minus a
// day is 2026-12-31T00:30 wherever the server runs.
func Before(slot string, d time.Duration) (string, error) {
	if len(slot) != len(slotLayout) {
		return "", errors.New("not a local date and time")
	}
	at, err := bizclock.At(slot[:10], slot[11:])
	if err != nil {
		return "", err
	}
	return at.Add(-d).In(bizclock.Zone()).Format(slotLayout), nil
}

// selectDue counts the people going by the channel each would be reminded on:
// their own choice, else their account's, else email. Contacts are never read.
const selectDue = `
SELECT count(*) FILTER (WHERE ch = 'email'), count(*) FILTER (WHERE ch = 'zalo'),
       COALESCE(array_agg(name ORDER BY position, id), '{}')
FROM (
  SELECT r.name, r.position, r.id, COALESCE(r.reminder_channel, m.reminder_channel, 'email') AS ch
  FROM responses r LEFT JOIN members m ON m.id = r.member
  WHERE r.meetup = $1 AND r.rsvp = 'going'
) g`

func (s *Service) reminders(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	caller, err := s.sessions.Caller(r)
	if err != nil {
		failed(w, r, err)
		return
	}
	if caller.MemberID == "" && caller.Role == "" {
		apikit.Write(w, r, apikit.Unauthenticated())
		return
	}
	id := r.PathValue("id")
	var organizer string
	var chosen *string
	if err := s.pool.QueryRow(ctx, `SELECT organizer, chosen_slot FROM meetups WHERE id = $1`, id).Scan(&organizer, &chosen); err != nil {
		failed(w, r, err)
		return
	}
	if caller.Role != "admin" && organizer != caller.MemberID {
		// A meetup the caller has no part in does not exist for them; one they answered in is theirs to read, not to run.
		var one int
		err := s.pool.QueryRow(ctx, `SELECT 1 FROM responses WHERE meetup = $1 AND member = $2 LIMIT 1`, id, caller.MemberID).Scan(&one)
		if err != nil {
			if isNoRows(err) {
				err = apikit.NotFound()
			}
			failed(w, r, err)
			return
		}
		apikit.Write(w, r, apikit.E(http.StatusForbidden, apikit.CodeDenied, "Only the organizer can see the reminders."))
		return
	}

	out := map[string]any{"state": "waiting", "entries": []map[string]any{}, "due": []string{}}
	if chosen == nil {
		w.Header().Set("Cache-Control", "no-store")
		apikit.JSON(w, http.StatusOK, out)
		return
	}
	var byEmail, byZalo int
	var due []string
	if err := s.pool.QueryRow(ctx, selectDue, id).Scan(&byEmail, &byZalo, &due); err != nil {
		failed(w, r, err)
		return
	}
	if due == nil {
		due = []string{}
	}
	entries := []map[string]any{}
	for _, e := range []struct {
		key string
		by  time.Duration
	}{{"day_before", 24 * time.Hour}, {"hour_before", time.Hour}} {
		at, err := Before(*chosen, e.by)
		if err != nil {
			failed(w, r, err)
			return
		}
		entries = append(entries, map[string]any{"key": e.key, "at": at, "by_email": byEmail, "by_zalo": byZalo})
	}
	out["state"], out["entries"], out["due"] = "scheduled", entries, due
	w.Header().Set("Cache-Control", "no-store")
	apikit.JSON(w, http.StatusOK, out)
}
