package day

import (
	"fmt"
	"time"
)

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
