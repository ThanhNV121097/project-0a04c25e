package survey

import (
	"slices"
	"sort"
	"strings"
)

// Row is one stored answer, the columns the aggregate reads.
type Row struct {
	ID         string
	Name       string
	RSVP       string
	FreeSlots  []string
	Area       string
	Budget     *int64
	Favourites string
	Allergies  string
}

// SlotResult is one proposed slot with the people who said they are free.
type SlotResult struct {
	Slot      string   `json:"slot"`
	Free      int      `json:"free"`
	People    int      `json:"people"`
	Names     []string `json:"names"`
	IsBestFit bool     `json:"is_best_fit"`
}

// AreaCount is one area and how many answers named it.
type AreaCount struct {
	Area  string `json:"area"`
	Count int    `json:"count"`
}

// Band is one budget band and how many answers fall in it.
type Band struct {
	Band  string `json:"band"`
	Count int    `json:"count"`
}

// Budget is the stated budgets of the answers that gave one.
type Budget struct {
	Min    *int64 `json:"min"`
	Max    *int64 `json:"max"`
	Median *int64 `json:"median"`
	Bands  []Band `json:"bands"`
}

// Preference is what one person likes and cannot have.
type Preference struct {
	Response   string `json:"response"`
	Name       string `json:"name"`
	Favourites string `json:"favourites"`
	Allergies  string `json:"allergies"`
}

// Results is the body of GET /v1/meetups/{id}/survey-results.
type Results struct {
	MeetupID    string       `json:"meetup_id"`
	InvitedN    int          `json:"invited_n"`
	Responses   int          `json:"responses"`
	Going       int          `json:"going"`
	NotGoing    int          `json:"not_going"`
	EasiestArea *AreaCount   `json:"easiest_area"`
	Budget      Budget       `json:"budget"`
	Slots       []SlotResult `json:"slots"`
	Areas       []AreaCount  `json:"areas"`
	Preferences []Preference `json:"preferences"`
}

// The SRS's budget bands (SURV-006.5), in the order the contract lists them.
const (
	bandLow  = "under_45000"
	bandMid  = "from_45000_to_55000"
	bandHigh = "from_55000"
)

// Aggregate reads the answers of one meetup. rows are in response order
// (position, id); slots are the meetup's proposed slots in stored order.
func Aggregate(meetupID string, slots []string, invited int, rows []Row) Results {
	res := Results{
		MeetupID:    meetupID,
		InvitedN:    max(invited, len(rows)),
		Responses:   len(rows),
		Slots:       slotResults(slots, rows),
		Areas:       areaCounts(rows),
		Preferences: make([]Preference, 0, len(rows)),
	}
	for _, r := range rows {
		switch r.RSVP {
		case "going":
			res.Going++
		case "not_going":
			res.NotGoing++
		}
		res.Preferences = append(res.Preferences, Preference{Response: r.ID, Name: r.Name, Favourites: r.Favourites, Allergies: r.Allergies})
	}
	if len(res.Areas) > 0 {
		first := res.Areas[0]
		res.EasiestArea = &first
	}
	res.Budget = budgetOf(rows)
	return res
}

func slotResults(slots []string, rows []Row) []SlotResult {
	people := 0
	for _, r := range rows {
		if r.RSVP != "not_going" {
			people++
		}
	}
	out := make([]SlotResult, 0, len(slots))
	best := -1
	for i, slot := range slots {
		s := SlotResult{Slot: slot, People: people, Names: []string{}}
		for _, r := range rows {
			if r.RSVP != "not_going" && slices.Contains(r.FreeSlots, slot) {
				s.Free++
				s.Names = append(s.Names, r.Name)
			}
		}
		out = append(out, s)
		// "YYYY-MM-DDTHH:mm" sorts in time order, so the earlier slot wins a tie
		// whatever order the slots were stored in.
		if s.Free > 0 && (best < 0 || s.Free > out[best].Free || (s.Free == out[best].Free && slot < out[best].Slot)) {
			best = i
		}
	}
	if best >= 0 {
		out[best].IsBestFit = true
	}
	return out
}

// areaCounts groups the named areas ignoring case and spacing; a group is
// labelled with the spelling of the earliest answer.
func areaCounts(rows []Row) []AreaCount {
	index := map[string]int{}
	out := []AreaCount{}
	for _, r := range rows {
		label := strings.Join(strings.Fields(r.Area), " ")
		if label == "" {
			continue
		}
		key := strings.ToLower(label)
		if i, ok := index[key]; ok {
			out[i].Count++
			continue
		}
		index[key] = len(out)
		out = append(out, AreaCount{Area: label, Count: 1})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Area < out[j].Area
	})
	return out
}

// budgetOf takes the answers that state a budget above zero; a 0 or missing
// budget is "not stated".
func budgetOf(rows []Row) Budget {
	b := Budget{Bands: []Band{{Band: bandLow}, {Band: bandMid}, {Band: bandHigh}}}
	var values []int64
	for _, r := range rows {
		if r.Budget == nil || *r.Budget <= 0 {
			continue
		}
		v := *r.Budget
		values = append(values, v)
		switch {
		case v < 45000:
			b.Bands[0].Count++
		case v < 55000:
			b.Bands[1].Count++
		default:
			b.Bands[2].Count++
		}
	}
	if len(values) == 0 {
		return b
	}
	slices.Sort(values)
	lo, hi := values[0], values[len(values)-1]
	n := len(values)
	mid := values[n/2]
	if n%2 == 0 {
		mid = (values[n/2-1] + values[n/2] + 1) / 2
	}
	b.Min, b.Max, b.Median = &lo, &hi, &mid
	return b
}
