package day

import (
	"strings"
	"testing"
	"time"
)

func TestLocationIsFixedUTCMinusFive(t *testing.T) {
	name, offset := time.Date(2024, time.December, 1, 0, 0, 0, 0, Location).Zone()
	if name != "EST" || offset != -5*60*60 {
		t.Fatalf("got %s (%d), want EST (-18000)", name, offset)
	}
}

func TestNowUsesLocation(t *testing.T) {
	if now := Now(); now.Location() != Location {
		t.Fatalf("Now() is in %s, want %s", now.Location(), Location)
	}
}

func TestResolveDefaultsInDecember(t *testing.T) {
	now := time.Date(2024, time.December, 3, 12, 0, 0, 0, Location)
	target, err := Resolve(now, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if target.Year != 2024 || target.Day != 3 {
		t.Fatalf("got %+v, want 2024 day 3", target)
	}
}

func TestResolveOutsideDecemberRequiresDay(t *testing.T) {
	now := time.Date(2024, time.November, 3, 12, 0, 0, 0, Location)
	if _, err := Resolve(now, 0, 0); err == nil {
		t.Fatal("expected an error")
	}
}

func TestResolveExplicitDayOutsideDecember(t *testing.T) {
	now := time.Date(2024, time.November, 3, 12, 0, 0, 0, Location)
	target, err := Resolve(now, 0, 12)
	if err != nil {
		t.Fatal(err)
	}
	if target.Year != 2024 || target.Day != 12 {
		t.Fatalf("got %+v, want 2024 day 12", target)
	}
}

func TestResolveExplicitYearAndDay(t *testing.T) {
	now := time.Date(2024, time.November, 3, 12, 0, 0, 0, Location)
	target, err := Resolve(now, 2021, 7)
	if err != nil {
		t.Fatal(err)
	}
	if target.Year != 2021 || target.Day != 7 {
		t.Fatalf("got %+v, want 2021 day 7", target)
	}
}

func TestResolveRejectsInvalidDay(t *testing.T) {
	now := time.Date(2024, time.December, 3, 12, 0, 0, 0, Location)
	for _, day := range []int{-1, 26} {
		if _, err := Resolve(now, 2024, day); err == nil {
			t.Fatalf("expected day %d to fail", day)
		}
	}
}

func TestResolveRejectsOldYear(t *testing.T) {
	now := time.Date(2024, time.December, 3, 12, 0, 0, 0, Location)
	if _, err := Resolve(now, 2014, 1); err == nil {
		t.Fatal("expected an error")
	}
}

func TestResolveAfterChristmasRequiresDay(t *testing.T) {
	now := time.Date(2024, time.December, 27, 12, 0, 0, 0, Location)
	if _, err := Resolve(now, 0, 0); err == nil {
		t.Fatal("expected an error")
	}
}

func TestResolveDecemberFirstInUTCIsStillNovemberInEST(t *testing.T) {
	now := time.Date(2024, time.December, 1, 4, 30, 0, 0, time.UTC).In(Location)
	if _, err := Resolve(now, 0, 0); err == nil {
		t.Fatal("expected an error before midnight EST")
	}
}

func TestResolveDecemberFirstAfterMidnightEST(t *testing.T) {
	now := time.Date(2024, time.December, 1, 5, 0, 0, 0, time.UTC).In(Location)
	target, err := Resolve(now, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if target.Year != 2024 || target.Day != 1 {
		t.Fatalf("got %+v, want 2024 day 1", target)
	}
}

func TestResolveNewYearInUTCIsStillDecemberInEST(t *testing.T) {
	now := time.Date(2026, time.January, 1, 2, 0, 0, 0, time.UTC).In(Location)
	_, err := Resolve(now, 0, 0)
	if err == nil {
		t.Fatal("expected an error after Christmas")
	}
	if !strings.Contains(err.Error(), "December 31") {
		t.Fatalf("got %q, want an error mentioning December 31", err)
	}
}
