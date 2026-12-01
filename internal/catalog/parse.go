package catalog

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// baseColumns are the non-category columns of the source CSV. Everything else
// must be a known category code, so an updated dataset with new tags fails
// loudly instead of silently dropping them.
var baseColumns = []string{
	"Year", "Day", "Title", "Cmnts", "Thread", "P1Desc", "P2Desc",
	"P1Lead", "P2Lead", "P2Trail", "P1LOC", "P2LOC",
}

func parseRows(csvData []byte, categories []*Category, byCode map[string]*Category) ([]*Puzzle, error) {
	reader := csv.NewReader(bytes.NewReader(csvData))
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read puzzles.csv header: %w", err)
	}
	index := make(map[string]int, len(header))
	for i, name := range header {
		name = strings.TrimSpace(name)
		index[name] = i
	}
	for _, name := range baseColumns {
		if _, ok := index[name]; !ok {
			return nil, fmt.Errorf("puzzles.csv is missing column %q", name)
		}
	}
	known := make(map[string]bool, len(baseColumns))
	for _, name := range baseColumns {
		known[name] = true
	}
	present := make(map[string]bool, len(categories))
	for _, name := range header {
		name = strings.TrimSpace(name)
		if known[name] {
			continue
		}
		if _, ok := byCode[name]; !ok {
			return nil, fmt.Errorf("puzzles.csv has unknown column %q; add it to categories.toml", name)
		}
		present[name] = true
	}
	if len(present) == 0 {
		return nil, fmt.Errorf("puzzles.csv has no category columns")
	}
	// Keep the categories.toml order, which follows the source guide, rather
	// than the CSV column order.
	var codes []string
	for _, category := range categories {
		if present[category.Code] {
			codes = append(codes, category.Code)
		}
	}

	var puzzles []*Puzzle
	row := 1 // header is row 1
	for {
		record, err := reader.Read()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("puzzles.csv row %d: %w", row+1, err)
		}
		row++
		if len(record) <= index["Title"] {
			continue
		}
		puzzle, err := parseRecord(record, index, codes, byCode)
		if err != nil {
			return nil, fmt.Errorf("puzzles.csv row %d: %w", row, err)
		}
		puzzles = append(puzzles, puzzle)
	}
	if len(puzzles) == 0 {
		return nil, fmt.Errorf("puzzles.csv has no rows")
	}
	return puzzles, nil
}

func parseRecord(record []string, index map[string]int, codes []string, byCode map[string]*Category) (*Puzzle, error) {
	get := func(name string) string {
		i, ok := index[name]
		if !ok || i >= len(record) {
			return ""
		}
		return strings.TrimSpace(record[i])
	}
	year, err := strconv.Atoi(get("Year"))
	if err != nil {
		return nil, fmt.Errorf("bad year %q", get("Year"))
	}
	day, err := strconv.Atoi(get("Day"))
	if err != nil {
		return nil, fmt.Errorf("bad day %q", get("Day"))
	}
	title := get("Title")
	if title == "" {
		return nil, fmt.Errorf("%d/%d has no title", year, day)
	}
	puzzle := &Puzzle{
		Year:      year,
		Day:       day,
		Title:     title,
		Comments:  atoi(get("Cmnts")),
		ThreadURL: get("Thread"),
		DescPart1: atoi(get("P1Desc")),
		DescPart2: atoi(get("P2Desc")),
		LOCPart1:  atoi(get("P1LOC")),
		LOCPart2:  atoi(get("P2LOC")),
		Lead1:     seconds(get("P1Lead")),
		Lead2:     seconds(get("P2Lead")),
		Trail2:    seconds(get("P2Trail")),
	}
	if puzzle.Lead2 <= 0 {
		return nil, fmt.Errorf("%d/%d has no part two solve time", year, day)
	}
	for _, code := range codes {
		if get(code) == "" {
			continue
		}
		category, ok := byCode[code]
		if !ok {
			return nil, fmt.Errorf("unknown category code %q", code)
		}
		puzzle.Codes = append(puzzle.Codes, code)
		puzzle.Categories = append(puzzle.Categories, category)
	}
	return puzzle, nil
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func seconds(s string) time.Duration {
	n, _ := strconv.Atoi(s)
	if n <= 0 {
		return 0
	}
	return time.Duration(n) * time.Second
}

// FormatDuration renders a duration the way the source guide does, as
// h:mm:ss with no zero-padding on the hours.
func FormatDuration(d time.Duration) string {
	if d <= 0 {
		return "-"
	}
	total := int64(d / time.Second)
	return fmt.Sprintf("%d:%02d:%02d", total/3600, total/60%60, total%60)
}
