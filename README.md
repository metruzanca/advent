# advent

A language agnostic Advent of Code runner and generator for Go, Gleam, JavaScript, and C#. Inspired by [gladvent](https://github.com/TanklesXL/gladvent).

## Features
- Currently supports: Go, Gleam, JavaScript, C#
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

C#:

```csharp
namespace Aoc2024;

public static class Day01
{
    // Optional
    // public static T Parse(string input) { ... }

    public static object Part1(string input) { throw new NotImplementedException("not implemented"); }
    public static object Part2(string input) { throw new NotImplementedException("not implemented"); }
}
```

C# answers can be any type. `int`, `long`, and `string` are printed directly, other values with their invariant-culture `ToString()`.

## Adding a language

See [docs/adding-languages.md](docs/adding-languages.md) for the full list of places to touch when adding support for another language.

## Inputs

Inputs are shared by every language in `inputs/<year>/` and downloaded from:

```text
https://adventofcode.com/<year>/day/<day>/input
```

Set `AOC_SESSION` to your AoC `session` cookie.

Example files can be committed. Puzzle inputs should not be committed.
