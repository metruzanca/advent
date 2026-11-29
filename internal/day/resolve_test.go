package day

import (
	"testing"
	"time"
)

func TestResolveDefaultsInDecember(t *testing.T) {
	now := time.Date(2024, time.December, 3, 12, 0, 0, 0, time.UTC)
	target, err := Resolve(now, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if target.Year != 2024 || target.Day != 3 {
		t.Fatalf("got %+v, want 2024 day 3", target)
	}
}

func TestResolveOutsideDecemberRequiresDay(t *testing.T) {
	now := time.Date(2024, time.November, 3, 12, 0, 0, 0, time.UTC)
	if _, err := Resolve(now, 0, 0); err == nil {
		t.Fatal("expected an error")
	}
}

func TestResolveExplicitDayOutsideDecember(t *testing.T) {
	now := time.Date(2024, time.November, 3, 12, 0, 0, 0, time.UTC)
	target, err := Resolve(now, 0, 12)
	if err != nil {
		t.Fatal(err)
	}
	if target.Year != 2024 || target.Day != 12 {
		t.Fatalf("got %+v, want 2024 day 12", target)
	}
}

func TestResolveExplicitYearAndDay(t *testing.T) {
	now := time.Date(2024, time.November, 3, 12, 0, 0, 0, time.UTC)
	target, err := Resolve(now, 2021, 7)
	if err != nil {
		t.Fatal(err)
	}
	if target.Year != 2021 || target.Day != 7 {
		t.Fatalf("got %+v, want 2021 day 7", target)
	}
}

func TestResolveRejectsInvalidDay(t *testing.T) {
	now := time.Date(2024, time.December, 3, 12, 0, 0, 0, time.UTC)
	for _, day := range []int{-1, 26} {
		if _, err := Resolve(now, 2024, day); err == nil {
			t.Fatalf("expected day %d to fail", day)
		}
	}
}

func TestResolveRejectsOldYear(t *testing.T) {
	now := time.Date(2024, time.December, 3, 12, 0, 0, 0, time.UTC)
	if _, err := Resolve(now, 2014, 1); err == nil {
		t.Fatal("expected an error")
	}
}

func TestResolveAfterChristmasRequiresDay(t *testing.T) {
	now := time.Date(2024, time.December, 27, 12, 0, 0, 0, time.UTC)
	if _, err := Resolve(now, 0, 0); err == nil {
		t.Fatal("expected an error")
	}
}
