// Package habits serves the two read-only figures behind /habits: the caller's
// statistics and the caller's meetup history. Nothing is stored; every number is
// worked out at request time from meetups, responses, orders and payments, and
// the caller's own member id (from the session) is the only identity input.
package habits

import (
	"regexp"
	"sort"
	"strings"
)

// Caps of the lists the page draws (services file §2).
const (
	maxVenues = 10
	maxDrinks = 10
	maxPayers = 20
)

// MeetupFact is one meetup of the caller's scope, read narrowly.
type MeetupFact struct {
	ID         string
	Status     string
	Venue      *string
	VenueName  *string
	ChosenSlot *string
	PaidBy     *string
	PaidByName *string
}

// HourCount is the number of ticked free slots that fall in one hour.
type HourCount struct {
	Hour int
	N    int64
}

// Drink is the cups ordered of one menu item.
type Drink struct {
	Item, Name string
	Orders     int64
}

// Debt is the unpaid total of one person who has a share in the caller's
// meetups, counting only the meetups the caller organised or paid for (0 for a
// person whose shares are all elsewhere or settled). Member is nil for a person
// known only by name.
type Debt struct {
	Member *string
	Name   string
	Owes   int64
}

// VenueVisits is the favourite café: the café, its name and its visit count.
type VenueVisits struct {
	Venue  string `json:"venue"`
	Name   string `json:"name"`
	Visits int64  `json:"visits"`
}

// VenueMeetups is one slice of the "Where you go" ring.
type VenueMeetups struct {
	Venue   string `json:"venue"`
	Name    string `json:"name"`
	Meetups int64  `json:"meetups"`
}

// DrinkCount is a drink and its cups.
type DrinkCount struct {
	Item   string `json:"item"`
	Name   string `json:"name"`
	Orders int64  `json:"orders"`
}

// Payer is one row of "Who pays and who owes".
type Payer struct {
	Name      string  `json:"name"`
	Member    *string `json:"member"`
	TimesPaid int64   `json:"times_paid"`
	StillOwes int64   `json:"still_owes"`
}

// Stats is the answer of GET /v1/habits/stats.
type Stats struct {
	MeetupsTogether int64          `json:"meetups_together"`
	UsualStartHour  *int           `json:"usual_start_hour"`
	FavouriteVenue  *VenueVisits   `json:"favourite_venue"`
	MostOrdered     *DrinkCount    `json:"most_ordered"`
	FreeHours       [24]int64      `json:"free_hours"`
	Venues          []VenueMeetups `json:"venues"`
	TopDrinks       []DrinkCount   `json:"top_drinks"`
	Payers          []Payer        `json:"payers"`
}

// slotPattern is the only shape of stored Vietnam wall-clock text whose hour is
// read; a malformed slot (an Admin edit can store one) is skipped, never an error.
var slotPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T([01]\d|2[0-3]):\d{2}$`)

// HourOf is the hour of a stored `YYYY-MM-DDTHH:mm` text, read off the text
// itself: no zone, server or browser, is involved.
func HourOf(slot string) (int, bool) {
	if !slotPattern.MatchString(slot) {
		return 0, false
	}
	return int(slot[11]-'0')*10 + int(slot[12]-'0'), true
}

// ranked is a name with a count, ordered the same way everywhere: higher count
// first, then lower-cased name, name and key, so ties do not depend on the
// database collation.
type ranked struct {
	key, name string
	n         int64
}

func rank(items []ranked) {
	sort.Slice(items, func(i, j int) bool {
		a, b := items[i], items[j]
		switch {
		case a.n != b.n:
			return a.n > b.n
		case !strings.EqualFold(a.name, b.name):
			return strings.ToLower(a.name) < strings.ToLower(b.name)
		case a.name != b.name:
			return a.name < b.name
		}
		return a.key < b.key
	})
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Fold turns the rows the four statements read into the response.
func Fold(meetups []MeetupFact, hours []HourCount, drinks []Drink, debts []Debt) Stats {
	out := Stats{Venues: []VenueMeetups{}, TopDrinks: []DrinkCount{}, Payers: []Payer{}}

	startHours := map[int]int64{}
	venueN := map[string]*ranked{}
	paid := map[string]int64{}
	for _, m := range meetups {
		if m.Status == "split" || m.Status == "settled" {
			out.MeetupsTogether++
		}
		if m.ChosenSlot != nil {
			if h, ok := HourOf(*m.ChosenSlot); ok {
				startHours[h]++
				out.FreeHours[h]++
			}
		}
		if m.Venue != nil {
			v := venueN[*m.Venue]
			if v == nil {
				v = &ranked{key: *m.Venue, name: deref(m.VenueName)}
				venueN[*m.Venue] = v
			}
			v.n++
		}
		if m.PaidBy != nil {
			paid[*m.PaidBy]++
		}
	}
	for _, h := range hours {
		if h.Hour >= 0 && h.Hour < 24 {
			out.FreeHours[h.Hour] += h.N
		}
	}

	// The earlier hour wins a tie, so the loop runs upward and keeps the first maximum.
	best := int64(0)
	for h := 0; h < 24; h++ {
		if startHours[h] > best {
			best = startHours[h]
			hour := h
			out.UsualStartHour = &hour
		}
	}

	venues := make([]ranked, 0, len(venueN))
	for _, v := range venueN {
		venues = append(venues, *v)
	}
	rank(venues)
	if len(venues) > 0 {
		out.FavouriteVenue = &VenueVisits{Venue: venues[0].key, Name: venues[0].name, Visits: venues[0].n}
	}
	for i, v := range venues {
		if i == maxVenues {
			break
		}
		out.Venues = append(out.Venues, VenueMeetups{Venue: v.key, Name: v.name, Meetups: v.n})
	}

	cups := make([]ranked, 0, len(drinks))
	for _, d := range drinks {
		cups = append(cups, ranked{key: d.Item, name: d.Name, n: d.Orders})
	}
	rank(cups)
	if len(cups) > 0 {
		out.MostOrdered = &DrinkCount{Item: cups[0].key, Name: cups[0].name, Orders: cups[0].n}
	}
	for i, d := range cups {
		if i == maxDrinks {
			break
		}
		out.TopDrinks = append(out.TopDrinks, DrinkCount{Item: d.key, Name: d.name, Orders: d.n})
	}

	out.Payers = foldPayers(meetups, paid, debts)
	return out
}

// foldPayers merges who paid the venue with who still owes. A person is their
// member id when they have one, else their lower-cased name.
func foldPayers(meetups []MeetupFact, paid map[string]int64, debts []Debt) []Payer {
	people := map[string]*Payer{}
	person := func(key string, member *string, name string) *Payer {
		p := people[key]
		if p == nil {
			p = &Payer{Member: member, Name: name}
			people[key] = p
		}
		return p
	}
	for _, m := range meetups {
		if m.PaidBy == nil {
			continue
		}
		id := *m.PaidBy
		p := person("m:"+id, m.PaidBy, deref(m.PaidByName))
		p.TimesPaid = paid[id]
	}
	for _, d := range debts {
		key := "n:" + strings.ToLower(d.Name)
		if d.Member != nil {
			key = "m:" + *d.Member
		}
		person(key, d.Member, d.Name).StillOwes += d.Owes
	}
	list := make([]Payer, 0, len(people))
	for _, p := range people {
		list = append(list, *p)
	}
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i], list[j]
		switch {
		case a.StillOwes != b.StillOwes:
			return a.StillOwes > b.StillOwes
		case a.TimesPaid != b.TimesPaid:
			return a.TimesPaid > b.TimesPaid
		case !strings.EqualFold(a.Name, b.Name):
			return strings.ToLower(a.Name) < strings.ToLower(b.Name)
		case a.Name != b.Name:
			return a.Name < b.Name
		}
		return deref(a.Member) < deref(b.Member)
	})
	if len(list) > maxPayers {
		list = list[:maxPayers]
	}
	return list
}
