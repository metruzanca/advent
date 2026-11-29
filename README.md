# advent

A language agnostic Advent of Code runner and generator for Go, Gleam, and JavaScript. Inspired by [gladvent](https://github.com/TanklesXL/gladvent).

## Features
- Currently supports: Go, Gleam, Js
- All standard language tooling e.g. lsp and packages works as normal
- Handles project scaffolding so you can get started as soon as new day drops
- Shared input files and automatic fetching from AoC if `AOC_COOKIE` env var is set
- Both parts as functions with optional `parse` function to handle input transformation shared across parts
- Watch mode via `--watch` for fast iteration
- Run against example files with `--example` to help with troubleshooting
- Save results with `--save` to enable TDD-like refactoring of solutions
- View function timings with `--time` for all 3 functions (if `--save` is also present, timing will be saved as well)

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
advent new # if december, will use today's day (UTC-5/EST)
advent run # if december, will use today's day
```
## Solution file examples:

Each day has `part1`, `part2`, and an optional `parse`. Without `parse`, parts receive the raw input string.

Go:

```go
package day01

// Optional
// func Parse(input string) T` or `(T, error) {}
func Part1(input string) int { panic("not implemented") }
func Part2(input string) int { panic("not implemented") }
```

Gleam:

```gleam
// Optional
// pub fn parse(input: String) -> T {  }
pub fn part1(input: String) -> Int { todo }
pub fn part2(input: String) -> Int { todo }
```

JavaScript:

```js
// Optional
// export function parse(input) {}
export function part1(input) { throw new Error("not implemented"); }
export function part2(input) { throw new Error("not implemented"); }
```

## Inputs

Inputs are shared by every language in `inputs/<year>/` and downloaded from:

```text
https://adventofcode.com/<year>/day/<day>/input
```

Set `AOC_SESSION` to your AoC `session` cookie.

Example files can be committed. Puzzle inputs should not be committed.
