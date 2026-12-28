package responses

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
)

const (
	maxName       = 80
	maxArea       = 60
	maxFavourites = 120
	maxAllergies  = 120
	maxContact    = 120
	maxFreeSlots  = 20
	maxBudget     = 1_000_000_000_000
)

// meetup is what an answer is judged against: the slots proposed and, once the
// organizer has locked, the one chosen.
type meetup struct {
	id     string
	slots  []string
	chosen string
}

func (m meetup) locked() bool { return m.chosen != "" }

type nullStr struct {
	set bool
	v   *string
}

type nullInt struct {
	set bool
	v   *int64
}

// input is the body of a create or an edit, every field optional.
type input struct {
	name, rsvp, area, favourites, allergies *string
	free                                    *[]string
	budget                                  nullInt
	channel, contact                        nullStr
}

// merged is what the row holds after the write.
type merged struct {
	name, rsvp, area, favourites, allergies string
	free                                    []string
	budget                                  *int64
	channel, contact                        *string
}

func fromRow(r *Row) merged {
	free := r.FreeSlots
	if free == nil {
		free = []string{}
	}
	return merged{name: r.Name, rsvp: r.RSVP, area: r.Area, favourites: r.Favourites, allergies: r.Allergies,
		free: free, budget: r.Budget, channel: r.Channel, contact: r.Contact}
}

func detail(field, code, msg string) apikit.Detail {
	return apikit.Detail{Field: field, Code: code, Message: msg}
}

func tooLong(field string, limit int) apikit.Detail {
	return detail(field, "TOO_LONG", fmt.Sprintf("At most %d characters.", limit))
}

// invalid is a 422 whose sentence is the first problem's.
func invalid(details []apikit.Detail) *apikit.Error {
	return apikit.E(http.StatusUnprocessableEntity, apikit.CodeValidation, details[0].Message, details...)
}

func slotsClosed() *apikit.Error {
	return apikit.E(http.StatusConflict, apikit.CodeConflict, "The time is locked in, so free times can no longer change.",
		detail("free_slots", "SLOTS_CLOSED", "The time is locked in."))
}

func alreadyAnswered() *apikit.Error {
	return apikit.E(http.StatusConflict, apikit.CodeConflict, "You have already answered. Update your answer instead.",
		detail("member", "ALREADY_ANSWERED", "You have already answered."))
}

// parseNullStr reads a field that may be text or null; an absent field is unset.
func parseNullStr(field string, raw json.RawMessage) (nullStr, *apikit.Detail) {
	lit := bytes.TrimSpace(raw)
	if len(lit) == 0 {
		return nullStr{}, nil
	}
	if string(lit) == "null" {
		return nullStr{set: true}, nil
	}
	var s string
	if json.Unmarshal(lit, &s) != nil {
		d := detail(field, "INVALID_TYPE", "Must be text.")
		return nullStr{}, &d
	}
	return nullStr{set: true, v: &s}, nil
}

// parseNullInt reads a whole number or null; 40000.5 and "40000" are not whole numbers.
func parseNullInt(field string, raw json.RawMessage) (nullInt, *apikit.Detail) {
	lit := bytes.TrimSpace(raw)
	if len(lit) == 0 {
		return nullInt{}, nil
	}
	if string(lit) == "null" {
		return nullInt{set: true}, nil
	}
	n, err := strconv.ParseInt(string(lit), 10, 64)
	if err != nil {
		d := detail(field, "INVALID_TYPE", "Must be a whole number.")
		return nullInt{}, &d
	}
	return nullInt{set: true, v: &n}, nil
}

// text trims p and counts it in characters against limit.
func text(field string, p *string, limit int, dst *string, ds *[]apikit.Detail) {
	if p == nil {
		return
	}
	v := strings.TrimSpace(*p)
	if utf8.RuneCountInString(v) > limit {
		*ds = append(*ds, tooLong(field, limit))
		return
	}
	*dst = v
}

// checkSlots validates the shape of a list of free times and, before the lock,
// that each was proposed. It returns the list sorted, which is how it is stored.
func checkSlots(in []string, m meetup) ([]string, *apikit.Detail) {
	if len(in) > maxFreeSlots {
		d := detail("free_slots", "TOO_MANY", fmt.Sprintf("At most %d times.", maxFreeSlots))
		return nil, &d
	}
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		switch {
		case slices.Contains(out, s):
			d := detail("free_slots", "DUPLICATE", "A time is listed twice.")
			return nil, &d
		case !m.locked() && !slices.Contains(m.slots, s):
			d := detail("free_slots", "NOT_IN_SET", "Choose from the times that were proposed.")
			return nil, &d
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return out, nil
}

// merge applies in to the stored answer (nil for a new one) and returns what the
// row will hold, or the 422 or 409 the write earns. Field problems come first,
// in the order of the form; a closed vote is only reported when the rest is valid.
func merge(in input, cur *Row, m meetup) (merged, *apikit.Error) {
	create := cur == nil
	out := merged{free: []string{}}
	if !create {
		out = fromRow(cur)
	}
	var ds []apikit.Detail

	switch {
	case in.name != nil:
		n := strings.TrimSpace(*in.name)
		switch {
		case n == "":
			ds = append(ds, detail("name", "REQUIRED", "Enter your name."))
		case utf8.RuneCountInString(n) > maxName:
			ds = append(ds, tooLong("name", maxName))
		default:
			out.name = n
		}
	case create:
		ds = append(ds, detail("name", "REQUIRED", "Enter your name."))
	}

	switch {
	case in.rsvp != nil:
		if v := strings.TrimSpace(*in.rsvp); v == "going" || v == "not_going" {
			out.rsvp = v
		} else {
			ds = append(ds, detail("rsvp", "NOT_ALLOWED_VALUE", "Choose Going or Not going."))
		}
	case create:
		ds = append(ds, detail("rsvp", "REQUIRED", "Choose Going or Not going."))
	}

	// The list after this write is the stored one, or none for someone not going.
	expected := out.free
	if out.rsvp == "not_going" {
		expected = []string{}
	}
	closed := false
	if in.free != nil {
		asked, d := checkSlots(*in.free, m)
		switch {
		case d != nil:
			ds = append(ds, *d)
		case out.rsvp == "not_going" && len(asked) > 0:
			ds = append(ds, detail("free_slots", "NOT_ALLOWED_VALUE", "Someone who is not going has no free times."))
		case m.locked():
			closed = !slices.Equal(asked, expected)
		default:
			expected = asked
		}
	}
	out.free = expected

	text("area", in.area, maxArea, &out.area, &ds)
	if in.budget.set {
		switch v := in.budget.v; {
		case v == nil:
			out.budget = nil
		case *v < 0 || *v > maxBudget:
			ds = append(ds, detail("budget", "OUT_OF_RANGE", "Must be a whole amount of dong from 0."))
		default:
			out.budget = v
		}
	}
	text("favourites", in.favourites, maxFavourites, &out.favourites, &ds)
	text("allergies", in.allergies, maxAllergies, &out.allergies, &ds)
	ds = mergeReminder(in, &out, ds)

	if len(ds) > 0 {
		return merged{}, invalid(ds)
	}
	if closed {
		return merged{}, slotsClosed()
	}
	return out, nil
}

// mergeReminder applies the reminder pair: a channel needs a contact and a
// contact needs a channel, and a null channel clears both. Only a body that
// touches the pair is held to it, so a row an Admin left half-filled can still
// have its name changed.
func mergeReminder(in input, out *merged, ds []apikit.Detail) []apikit.Detail {
	if !in.channel.set && !in.contact.set {
		return ds
	}
	if in.channel.set {
		out.channel = nil
		if v := in.channel.v; v != nil {
			switch c := strings.TrimSpace(*v); c {
			case "email", "zalo":
				out.channel = &c
			default:
				ds = append(ds, detail("reminder_channel", "NOT_ALLOWED_VALUE", "Choose email or Zalo."))
			}
		} else if !in.contact.set || in.contact.v == nil {
			out.contact = nil
		}
	}
	if in.contact.set {
		out.contact = nil
		if v := in.contact.v; v != nil {
			c := strings.TrimSpace(*v)
			switch {
			case utf8.RuneCountInString(c) > maxContact:
				ds = append(ds, tooLong("reminder_contact", maxContact))
			case c != "":
				out.contact = &c
			}
		}
	}
	if len(ds) > 0 && slices.ContainsFunc(ds, func(d apikit.Detail) bool { return strings.HasPrefix(d.Field, "reminder_") }) {
		return ds
	}
	switch {
	case out.channel != nil && out.contact == nil:
		ds = append(ds, detail("reminder_contact", "REQUIRED", "Enter your email address or Zalo number."))
	case out.channel == nil && out.contact != nil:
		ds = append(ds, detail("reminder_channel", "REQUIRED", "Choose email or Zalo."))
	}
	return ds
}
