package survey

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func i64(n int64) *int64 { return &n }

const (
	slotA = "2026-12-30T15:00"
	slotB = "2026-12-31T10:00"
	slotC = "2026-12-31T19:00"
)

func voteRows() []Row {
	return []Row{
		{ID: "r1", Name: "Tuan", RSVP: "going", FreeSlots: []string{slotA, slotB}, Area: "District 3", Budget: i64(40000), Favourites: "Cà phê muối", Allergies: "peanuts"},
		{ID: "r2", Name: "An", RSVP: "going", FreeSlots: []string{slotA}, Area: "district  3", Budget: i64(50000), Favourites: "Trà đào"},
		{ID: "r3", Name: "Binh", RSVP: "going", FreeSlots: []string{slotA}, Area: "Bình Thạnh", Budget: i64(60000)},
		{ID: "r4", Name: "Chi", RSVP: "not_going"},
	}
}

func TestAggregateMatchesTheAnswers(t *testing.T) {
	got := Aggregate("m-vote", []string{slotB, slotA, slotC}, 6, voteRows())
	if got.InvitedN != 6 || got.Responses != 4 || got.Going != 3 || got.NotGoing != 1 {
		t.Fatalf("counts: %+v", got)
	}
	want := []SlotResult{
		{Slot: slotB, Free: 1, People: 3, Names: []string{"Tuan"}},
		{Slot: slotA, Free: 3, People: 3, Names: []string{"Tuan", "An", "Binh"}, IsBestFit: true},
		{Slot: slotC, Free: 0, People: 3, Names: []string{}},
	}
	if !reflect.DeepEqual(got.Slots, want) {
		t.Fatalf("slots: %+v", got.Slots)
	}
	if got.EasiestArea == nil || got.EasiestArea.Area != "District 3" || got.EasiestArea.Count != 2 {
		t.Fatalf("easiest area: %+v", got.EasiestArea)
	}
	if len(got.Areas) != 2 || got.Areas[1].Area != "Bình Thạnh" {
		t.Fatalf("areas: %+v", got.Areas)
	}
	b := got.Budget
	if *b.Min != 40000 || *b.Max != 60000 || *b.Median != 50000 {
		t.Fatalf("budget: %d %d %d", *b.Min, *b.Max, *b.Median)
	}
	for i, band := range b.Bands {
		if band.Count != 1 {
			t.Fatalf("band %d: %+v", i, band)
		}
	}
	if len(got.Preferences) != 4 || got.Preferences[0].Allergies != "peanuts" || got.Preferences[3].Favourites != "" {
		t.Fatalf("preferences: %+v", got.Preferences)
	}
}

func TestBestFitIsTheEarlierSlotOnATieWhateverTheStoredOrder(t *testing.T) {
	rows := []Row{
		{ID: "1", Name: "Tuan", RSVP: "going", FreeSlots: []string{slotA}},
		{ID: "2", Name: "An", RSVP: "going", FreeSlots: []string{slotA}},
		{ID: "3", Name: "Binh", RSVP: "going", FreeSlots: []string{slotB}},
		{ID: "4", Name: "Dung", RSVP: "pending", FreeSlots: []string{slotB}},
	}
	got := Aggregate("m", []string{slotB, slotA}, 0, rows)
	if got.Slots[0].IsBestFit || !got.Slots[1].IsBestFit {
		t.Fatalf("the earlier slot should win the tie: %+v", got.Slots)
	}
}

func TestNoSlotIsBestWhenNobodyIsFree(t *testing.T) {
	got := Aggregate("m", []string{slotA, slotB}, 0, []Row{{ID: "1", Name: "Tuan", RSVP: "pending"}})
	for _, s := range got.Slots {
		if s.IsBestFit || s.Free != 0 || s.People != 1 {
			t.Fatalf("%+v", s)
		}
	}
}

func TestBudgetBandEdgesAndTheMedianOfAnEvenCount(t *testing.T) {
	var rows []Row
	for _, v := range []int64{44999, 45000, 54999, 55000} {
		rows = append(rows, Row{RSVP: "going", Budget: i64(v)})
	}
	b := Aggregate("m", nil, 0, rows).Budget
	if b.Bands[0].Count != 1 || b.Bands[1].Count != 2 || b.Bands[2].Count != 1 {
		t.Fatalf("bands: %+v", b.Bands)
	}
	// (45000 + 54999 + 1) / 2: the mean of the two middle values, rounded half up.
	if *b.Median != 50000 {
		t.Fatalf("median %d", *b.Median)
	}
}

func TestAnEmptyMeetupHasZeroCountsAndNullFigures(t *testing.T) {
	got := Aggregate("m-empty", []string{slotA}, 3, nil)
	if got.InvitedN != 3 || got.Responses != 0 || got.EasiestArea != nil || got.Budget.Min != nil || got.Budget.Median != nil || len(got.Budget.Bands) != 3 {
		t.Fatalf("%+v", got)
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"easiest_area":null`, `"min":null`, `"areas":[]`, `"preferences":[]`, `"names":[]`} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("missing %s in %s", want, raw)
		}
	}
}

func TestAZeroOrMissingBudgetIsNotStated(t *testing.T) {
	got := Aggregate("m", nil, 0, []Row{{RSVP: "going", Budget: i64(0)}, {RSVP: "going"}})
	if got.Budget.Min != nil || got.Budget.Bands[0].Count != 0 {
		t.Fatalf("%+v", got.Budget)
	}
}

func TestInvitedNIsTheLargerOfInvitedAndResponses(t *testing.T) {
	if got := Aggregate("m", nil, 2, voteRows()); got.InvitedN != 4 {
		t.Fatalf("invited_n %d", got.InvitedN)
	}
}

func TestDayOfKeepsTheWrittenDay(t *testing.T) {
	if got := dayOf("2027-01-01T00:30"); got != "2027-01-01" {
		t.Fatal(got)
	}
}
