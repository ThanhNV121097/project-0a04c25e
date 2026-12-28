package habits

import (
	"fmt"
	"reflect"
	"testing"
)

func p(s string) *string { return &s }

func meetup(id, status string) MeetupFact { return MeetupFact{ID: id, Status: status} }

func TestMeetupsTogetherCountsOnlySplittingOrSettled(t *testing.T) {
	got := Fold([]MeetupFact{meetup("a", "settled"), meetup("b", "split"), meetup("c", "split"), meetup("d", "surveying")}, nil, nil, nil)
	if got.MeetupsTogether != 3 {
		t.Fatalf("meetups together: %d", got.MeetupsTogether)
	}
}

func TestUsualStartIsTheCommonestHourAndATieGoesToTheEarlierOne(t *testing.T) {
	at := func(slot string) MeetupFact { return MeetupFact{Status: "split", ChosenSlot: p(slot)} }
	got := Fold([]MeetupFact{at("2026-12-20T15:00"), at("2026-12-21T15:00"), at("2026-12-22T19:00")}, nil, nil, nil)
	if got.UsualStartHour == nil || *got.UsualStartHour != 15 {
		t.Fatalf("usual start: %v", got.UsualStartHour)
	}
	tie := Fold([]MeetupFact{at("2026-12-22T19:00"), at("2026-12-20T09:00")}, nil, nil, nil)
	if tie.UsualStartHour == nil || *tie.UsualStartHour != 9 {
		t.Fatalf("a tie goes to the earlier hour: %v", tie.UsualStartHour)
	}
}

func TestNoHistoryIsEmptyEverywhere(t *testing.T) {
	got := Fold(nil, nil, nil, nil)
	if got.MeetupsTogether != 0 || got.UsualStartHour != nil || got.FavouriteVenue != nil || got.MostOrdered != nil {
		t.Fatalf("figures: %+v", got)
	}
	if got.FreeHours != [24]int64{} || got.Venues == nil || got.TopDrinks == nil || got.Payers == nil ||
		len(got.Venues)+len(got.TopDrinks)+len(got.Payers) != 0 {
		t.Fatalf("lists must be empty, not null: %+v", got)
	}
}

func TestFavouriteVenueAndTheRing(t *testing.T) {
	at := func(id, name string) MeetupFact { return MeetupFact{Status: "settled", Venue: p(id), VenueName: p(name)} }
	got := Fold([]MeetupFact{at("v-3", "Cà phê Muối"), at("v-3", "Cà phê Muối"), at("v-3", "Cà phê Muối"), at("v-9", "Trà Sữa Hẻm")}, nil, nil, nil)
	if got.FavouriteVenue == nil || got.FavouriteVenue.Name != "Cà phê Muối" || got.FavouriteVenue.Visits != 3 {
		t.Fatalf("favourite: %+v", got.FavouriteVenue)
	}
	want := []VenueMeetups{{"v-3", "Cà phê Muối", 3}, {"v-9", "Trà Sữa Hẻm", 1}}
	if !reflect.DeepEqual(got.Venues, want) {
		t.Fatalf("ring: %+v", got.Venues)
	}
}

func TestATieBetweenVenuesIsBrokenByNameNotByInputOrder(t *testing.T) {
	at := func(id, name string) MeetupFact { return MeetupFact{Venue: p(id), VenueName: p(name)} }
	a := Fold([]MeetupFact{at("v-1", "Zeta"), at("v-2", "alpha")}, nil, nil, nil)
	b := Fold([]MeetupFact{at("v-2", "alpha"), at("v-1", "Zeta")}, nil, nil, nil)
	if a.FavouriteVenue.Name != "alpha" || !reflect.DeepEqual(a.Venues, b.Venues) {
		t.Fatalf("%+v vs %+v", a.Venues, b.Venues)
	}
}

func TestFreeHoursCountSlotsAndStartedMeetupsInVietnamHours(t *testing.T) {
	got := Fold(
		[]MeetupFact{{Status: "split", ChosenSlot: p("2026-12-20T15:00")}},
		[]HourCount{{15, 4}, {19, 1}, {0, 1}},
		nil, nil)
	if got.FreeHours[15] != 5 || got.FreeHours[19] != 1 || got.FreeHours[0] != 1 || got.FreeHours[17] != 0 {
		t.Fatalf("hours: %v", got.FreeHours)
	}
}

func TestAnHourIsReadFromTheTextWithoutAZone(t *testing.T) {
	for slot, want := range map[string]int{"2026-12-30T00:30": 0, "2026-12-30T23:59": 23, "2026-12-30T07:05": 7} {
		if h, ok := HourOf(slot); !ok || h != want {
			t.Fatalf("%s: %d %v", slot, h, ok)
		}
	}
	for _, bad := range []string{"", "garbage", "2026-12-30T24:00", "2026-12-30 15:00", "2026-12-30T15:00:00+07:00", "2026-12-30T7:00"} {
		if _, ok := HourOf(bad); ok {
			t.Fatalf("%q must be skipped", bad)
		}
	}
	got := Fold([]MeetupFact{{ChosenSlot: p("nonsense")}}, nil, nil, nil)
	if got.UsualStartHour != nil || got.FreeHours != [24]int64{} {
		t.Fatalf("a malformed slot counted: %+v", got)
	}
}

func TestDrinksAreListedMostOrderedFirstAndCapped(t *testing.T) {
	drinks := []Drink{{"mi-y", "Y", 3}, {"mi-x", "X", 6}}
	got := Fold(nil, nil, drinks, nil)
	if got.MostOrdered == nil || got.MostOrdered.Name != "X" || got.MostOrdered.Orders != 6 {
		t.Fatalf("most ordered: %+v", got.MostOrdered)
	}
	if len(got.TopDrinks) != 2 || got.TopDrinks[0].Name != "X" || got.TopDrinks[1].Orders != 3 {
		t.Fatalf("list: %+v", got.TopDrinks)
	}
	var many []Drink
	for i := 0; i < 15; i++ {
		many = append(many, Drink{fmt.Sprint("mi-", i), fmt.Sprint("Drink ", i), int64(i + 1)})
	}
	if got := Fold(nil, nil, many, nil); len(got.TopDrinks) != maxDrinks || got.TopDrinks[0].Orders != 15 {
		t.Fatalf("cap: %d", len(got.TopDrinks))
	}
}

func TestPayersMergeWhoPaidAndWhoOwes(t *testing.T) {
	paidBy := func(id, name string) MeetupFact { return MeetupFact{Status: "settled", PaidBy: p(id), PaidByName: p(name)} }
	got := Fold(
		[]MeetupFact{paidBy("m-a", "A"), paidBy("m-a", "A"), paidBy("m-q", "Q")},
		nil, nil,
		[]Debt{{p("m-b"), "B", 50000}, {p("m-b"), "B", 20000}, {nil, "guest lan", 10000}, {nil, "Guest Lan", 5000}, {p("m-q"), "Q", 0}})
	want := []Payer{
		{Name: "B", Member: p("m-b"), TimesPaid: 0, StillOwes: 70000},
		{Name: "guest lan", Member: nil, TimesPaid: 0, StillOwes: 15000},
		{Name: "A", Member: p("m-a"), TimesPaid: 2, StillOwes: 0},
		{Name: "Q", Member: p("m-q"), TimesPaid: 1, StillOwes: 0},
	}
	if !reflect.DeepEqual(got.Payers, want) {
		t.Fatalf("payers:\n got %+v\nwant %+v", got.Payers, want)
	}
}

func TestPayersAreCappedAtTwenty(t *testing.T) {
	var debts []Debt
	for i := 0; i < 30; i++ {
		debts = append(debts, Debt{p(fmt.Sprint("m-", i)), fmt.Sprint("P", i), int64(1000 + i)})
	}
	got := Fold(nil, nil, nil, debts)
	if len(got.Payers) != maxPayers || got.Payers[0].StillOwes != 1029 {
		t.Fatalf("%d, first %+v", len(got.Payers), got.Payers[0])
	}
}
