# advent

A language agnostic Advent of Code runner and generator for Go, Gleam, and JavaScript. Inspired by [gladvent](https://github.com/TanklesXL/gladvent).

`advent` handles project layout, shared inputs, AoC downloads, both parts, and watch mode. You edit the solution files.

## Requirements

- Go
- Gleam with the Erlang target
- Node.js

The tool does not install or bundle language runtimes.

## Install

```sh
go install github.com/metruzanca/advent@latest
```

Or download a release binary.

## Quick start

```sh
mkdir aoc
cd aoc
advent init go
export AOC_SESSION="your session cookie"
advent new
advent run
```

Add languages with `advent init gleam` or `advent init js`, then use `--lang go,gleam,js`. Without `AOC_SESSION`, `advent new` creates empty input files.

## Commands

- `advent init <go|gleam|js>`: initialize a language.
- `advent new`: create the day's solution and input files.
- `advent run`: run both parts.
- `advent version`: print version information.

Common flags: `--lang`, `--day`, `--year`, `--example`, `--watch`, `--save`, `--time`. Without `--lang`, commands use `default_language` from `advent.toml`. `--day` defaults to today in December and `--year` to the current year.

`--save` stores each successful part independently in `advent.toml`. If part 2 fails, part 1 is still saved.

Without `--example`, `run` compares each part against its saved result and prints `saved X == Y (match)` or `saved X != Y (mismatch)`. This makes saved answers useful as refactoring checks.

`--time` shows the `parse` step and both part timings. With `--save`, timings are stored next to the answers, and later `--time` runs show whether each timing is faster or slower:

```toml
1 = { part1 = '6', part2 = '3', parse_ns = 1453, part1_ns = 170, part2_ns = 100 }
```

`--example` runs `inputs/<year>/<day>.example.txt` instead of the puzzle input.

## Layout

```text
advent.toml
inputs/2024/01.txt
inputs/2024/01.example.txt
go/aoc2024/day01/solution.go
gleam/src/aoc_2024/day_01.gleam
js/aoc2024/day01.js
.advent/                    # generated, gitignored, safe to delete
```

Everything under `.advent/` is generated support code. It is recreated on the next run if deleted.

## Day files

Each day has `part1`, `part2`, and an optional `parse`. Without `parse`, parts receive the raw input string.

Go:

```go
package day01

func Part1(input string) int { panic("not implemented") }
func Part2(input string) int { panic("not implemented") }
```

Gleam:

```gleam
pub fn part1(input: String) -> Int { todo }
pub fn part2(input: String) -> Int { todo }
```

JavaScript:

```js
export function part1(input) { throw new Error("not implemented"); }
export function part2(input) { throw new Error("not implemented"); }
```

Optional parse forms:

- Go: `func Parse(input string) T` or `(T, error)`
- Gleam: `pub fn parse(input: String) -> T`
- JavaScript: `export function parse(input)`

## Packages

Use the normal language tools. The hidden runner picks up your visible project manifests.

```sh
(cd go && go get example.com/some/package)
(cd gleam && gleam add some_package)
(cd js && npm install some-package)
```

## Inputs

Inputs are shared by every language in `inputs/<year>/` and downloaded from:

```text
https://adventofcode.com/<year>/day/<day>/input
```

Set `AOC_SESSION` to your AoC `session` cookie.

Example files can be committed. Puzzle inputs should not be committed.

## Color

Output is colored on terminals and plain when piped.

```sh
advent run --color=always
advent run --color=never
NO_COLOR=1 advent run
```

Answers and paths stay unstyled for clean copy and paste.

## Development

```sh
go test ./...
go vet ./...
go build ./...
```

Optional Gleam integration test: `ADVENT_INTEGRATION=1 go test ./internal/lang/gleam -run TestRunIntegration`.
