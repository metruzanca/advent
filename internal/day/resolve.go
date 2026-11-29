package day

import (
	"fmt"
	"time"
)

// Location is the Advent of Code release timezone: fixed UTC-5 (EST).
// It only matters for choosing the default day and year in December, since that
// is when AoC unlocks puzzles at midnight EST. Machines in other timezones can
// then run `advent new` and `advent run` without flags and get the right day.
var Location = time.FixedZone("EST", -5*60*60)

// Now returns the current time in the AoC release timezone.
func Now() time.Time {
	return time.Now().In(Location)
}

type Target struct {
	Year int
	Day  int
}

func Resolve(now time.Time, year, day int) (Target, error) {
	if year == 0 {
		year = now.Year()
	}
	if day == 0 {
		if now.Month() != time.December {
			return Target{}, fmt.Errorf("day is not set and it is not December; pass --day (and optionally --year)")
		}
		if now.Day() > 25 {
			return Target{}, fmt.Errorf("today is December %d and Advent of Code has ended; pass --day", now.Day())
		}
		day = now.Day()
	}
	if day < 1 || day > 25 {
		return Target{}, fmt.Errorf("day must be between 1 and 25, got %d", day)
	}
	if year < 2015 {
		return Target{}, fmt.Errorf("year must be 2015 or later, got %d", year)
	}
	return Target{Year: year, Day: day}, nil
}

func (t Target) String() string {
	return fmt.Sprintf("%d day %02d", t.Year, t.Day)
}
