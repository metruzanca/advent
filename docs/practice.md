# Browsing past puzzles

`advent` ships an index of every past Advent of Code puzzle (2015-2025, 262
problems, 524 stars) inside the binary. It works offline and outside a
project, so you can look for practice problems before you even have an
`advent.toml`.

```sh
advent browse --category bfs --max-lead 10m
advent browse show 2019/14
advent browse similar 2021/15
```

## What each puzzle carries

| Field | Meaning |
|---|---|
| Title | the puzzle name, e.g. `Space Stoichiometry` |
| Categories | the topics it belongs to, from 22 possible tags |
| Lead, part one and two | average seconds to solve each part, over the first ten solvers |
| Trail | average seconds for the 2500th part two star |
| Description size | characters of problem statement, examples included |
| Solution size | lines of code in the author's reference solution, when published |
| Comments | replies in that day's solution megathread |
| Thread | link to the megathread, for hints and approaches |

The two time figures answer different questions:

- **lead** is how fast the elite solve it. It is the sort key the source guide
  uses, and it is what `difficulty` is derived from.
- **trail** is closer to how long a competent latecomer needs, since it
  measures the 2500th star rather than the first.

Neither is "how long a typical person takes". Both are aggregates published by
Topaz, binned by tens of stars, so early-year cohorts are small and noisy.

## Finding something to solve

```sh
advent browse                                   # pick categories interactively
advent browse --year 2019-2021 --sort lead      # easiest first in that range
advent browse --category grids --category bfs   # every listed category must match
advent browse --difficulty brutal --sort comments
advent browse --sort desc --limit 20 --reverse  # the wordiest statements
advent browse --unsolved --random --limit 1     # roll the dice
advent browse categories                        # rubrics and counts
advent browse categories dp                     # one category, ranked
advent browse years                             # year-level totals and rankings
```

Filters compose: `--year`, `--day`, `--category`, `--difficulty`,
`--min-lead`/`--max-lead`, `--min-trail`/`--max-trail`, `--text`,
`--solved`/`--unsolved`, `--sort`, `--reverse`, `--limit`, `--random`.

`solved` status comes from saved answers in `advent.toml` only, so a day
counts as solved once you have run it with `--save` (one star for part one,
two for part two). Advent does not contact adventofcode.com to check stars.

Scaffold the one you pick with:

```sh
advent browse new --category grids --max-lead 5m --random
advent browse new --year 2019 --day 14 --lang go
```

This writes the normal solution files and `inputs/<year>/<day>.txt`, so
`advent run --year 2019 --day 14` and `advent run --year 2019 --day 14 --save`
work exactly like a current-season day. Past inputs are downloadable as long
as `AOC_SESSION` is set; every day of a past year is unlocked.

## Finding something similar

```sh
advent browse similar 2019/14      # like Space Stoichiometry
advent browse similar --solved    # one list per day you have saved
```

Similarity is computed from three signals:

| Signal | Weight | Notes |
|---|---|---|
| Shared categories | 60% | weighted Jaccard, rarity-weighted: sharing `reverse` counts for much more than sharing `grids` |
| Solve time | 25% | log-scale distance between lead times |
| Problem size | 15% | log-scale distance in description characters and reference LOC |

Puzzles you have already solved are never suggested. Filters still apply to
the candidate pool, so `advent browse similar 2019/14 --max-lead 10m` asks for
the same flavour at an easier difficulty. Add `--new` to scaffold the best
match directly.

## Where the data comes from

`puzzles.csv` and `categories.toml` live in `internal/catalog/data/` and are
embedded with `go:embed`. Both are adapted from u/Boojum's annual
"A Categorization and Mega-Guide" series on r/adventofcode, 2026 edition:
[524 Stars: A Categorization and Mega-Guide](https://www.reddit.com/r/adventofcode/comments/1y6khlt/).

The timing columns were derived by that author from
[topaz/aoc-tmp-stats](https://github.com/topaz/aoc-tmp-stats), Topaz's
aggregated and anonymized solve-time data.

## Limitations

- The catalog covers 2015-2025. Each new season is added by the next annual
  update of the guide, so the year in progress is not searchable, and
  `advent browse similar` cannot compare against a puzzle from it.
- 2025 was a twelve-day season. Year totals in `advent browse years` sum
  per-puzzle averages, so they compare topics and difficulty, not seasons.
- `--solved` only sees answers saved locally. Puzzles solved in another
  checkout, or on the website without `advent run --save`, look unsolved.
