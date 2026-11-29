package datetimetool

import (
	"testing"
	"time"
)

func TestCalendarAddsAndSubtracts(t *testing.T) {
	loc := time.FixedZone("UTC", 0)
	now := time.Date(2026, 12, 22, 15, 0, 0, 0, loc)
	added, err := answer(now, loc, "UTC", "utc", Args{Operation: "add", Days: 3})
	if err != nil {
		t.Fatal(err)
	}
	if added["date"] != "2026-12-25" || added["weekday"] != "Friday" {
		t.Fatalf("add days = %+v", added)
	}
	week, err := answer(now, loc, "UTC", "utc", Args{Operation: "add", Date: "2026-12-22", Weeks: -1})
	if err != nil {
		t.Fatal(err)
	}
	if week["date"] != "2026-12-15" {
		t.Fatalf("subtract week = %+v", week)
	}
}

func TestCalendarNamesTheStay(t *testing.T) {
	loc := time.FixedZone("UTC", 0)
	now := time.Date(2026, 12, 22, 15, 0, 0, 0, loc)
	between, err := answer(now, loc, "UTC", "utc", Args{
		Operation: "between",
		Date:      "2026-12-22",
		OtherDate: "2026-12-25",
	})
	if err != nil {
		t.Fatal(err)
	}
	if between["nights"] != 3 || between["weekday"] != "Tuesday" {
		t.Fatalf("between = %+v", between)
	}
	next, err := answer(now, loc, "UTC", "utc", Args{Operation: "next_weekday", Date: "2026-12-22", Weekday: "Friday"})
	if err != nil {
		t.Fatal(err)
	}
	if next["date"] != "2026-12-25" {
		t.Fatalf("next Friday = %+v", next)
	}
	span, err := answer(now, loc, "UTC", "utc", Args{Operation: "week", Date: "2026-12-22"})
	if err != nil {
		t.Fatal(err)
	}
	if span["monday"] != "2026-12-21" || span["sunday"] != "2026-12-27" {
		t.Fatalf("week = %+v", span)
	}
}

func TestCalendarToolIsNamedCalendar(t *testing.T) {
	calendar, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if calendar.Name() != "calendar" {
		t.Fatalf("name = %s", calendar.Name())
	}
}
