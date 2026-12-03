# advent

A language agnostic Advent of Code runner and generator for Go, Gleam, JavaScript, C#, and Python. Inspired by [gladvent](https://github.com/TanklesXL/gladvent).

## Features
- Currently supports: Go, Gleam, JavaScript, C#, Python
- All standard language tooling e.g. lsp and packages works as normal
- Handles project scaffolding so you can get started as soon as new day drops
- Shared input files and automatic fetching from AoC if `AOC_COOKIE` env var is set
- Both parts as functions with optional `parse` function to handle input transformation shared across parts
- Watch mode via `--watch` for fast iteration
- Run against example files with `--example` to help with troubleshooting
- Save results with `--save` to enable TDD-like refactoring of solutions, and with `--example` to lock in example answers
- View function timings with `--time` for all 3 functions; each part runs 5 times and reports the mean with the slowest run dropped (if `--save` is also present, timing will be saved as well)
- Solution logs stream to the terminal from any language, while `--save` still stores only the final answer
- Browse all 262 past puzzles offline with `advent browse`, filter by topic or difficulty, and find puzzles similar to ones you solved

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

![Getting started: init, new, run, save, and the assertion on rerun](docs/gifs/getting-started.gif)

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

Python:

```python
# Optional
# def parse(input: str) -> T: ...

def part1(input: str) -> int:
    raise NotImplementedError("not implemented")

def part2(input: str) -> int:
    raise NotImplementedError("not implemented")
```

Python files live in `python/aoc<year>/day<dd>.py` and are imported as `aoc<year>.day<dd>`. Install dependencies with the interpreter you selected, or into a virtualenv under `python/`.

## Example inputs

A day can use a single example in `inputs/<year>/<dd>.example.txt`, or several examples in `inputs/<year>/<dd>.examples.toml`:

```toml
examples = [
  "one-line example",
  { input = """
multi
line
""", part1 = '6', part2 = '9' },
]
```

Each TOML entry runs in order after a non-empty plain example file. Entries can be plain strings when you do not need expected answers, or tables with `input`, `part1`, and `part2`. The file name and 1-based index label each run, so `--example` output stays unambiguous.

`advent run --example --save` writes answers for the plain example to `advent.toml` (`example1` and `example2`) and answers for `examples.toml` entries back into that TOML file. Comments in `examples.toml` are not preserved when the file is rewritten.

## Saved results

`--save` stores answers in `advent.toml`, and every language shares them:

```toml
[results.2024]
1 = { part1 = '123', part2 = '456', example1 = '6', example2 = '9' }
```

Running `advent run --example --save` fills `example1` and `example2` for the plain example file, which later `--example` runs compare against. Answers for `examples.toml` entries stay in that file instead of `advent.toml`. Timings saved with `--time` stay per language:

```toml
[timings.2024.go]
1 = { part1_ns = 170, part2_ns = 100 }
```

Timings are measured by running parse and the part five times in one process and averaging the results after discarding the slowest sample. Keeping the runs in one process lets JIT engines warm up, and discarding the slowest sample removes the cold first run.

## Language commands

`advent init` detects the installed executables for the language, shows the version of each, and asks which one to use:

```
Which JavaScript executable?
  1. node (v26.7.0)
  2. bun (1.4.5)
  3. deno (deno 2.9.8)
```

The choice is stored in `advent.toml`, so you can switch later by editing the file or re-running `advent init js`:

```toml
[js]
cmd = 'bun'

[python]
cmd = 'python3'
```

Without a `cmd` advent uses the language default (`go`, `gleam`, `node`, `dotnet`, `python3`). Node, Bun, and Deno are all supported for JavaScript; Bun and Deno are invoked with the flags they need. For Python, discovery only offers 3.9 and newer.

When not running in a terminal (CI, scripts), `advent init` keeps an existing command or picks the first detected one instead of prompting.

## Adding a language

See [docs/adding-languages.md](docs/adding-languages.md) for the full list of places to touch when adding support for another language.

## Practice problems

Every binary embeds a catalog of the 262 past puzzles (2015-2025) with their
topics, solve-time metrics, and megathread links:

```sh
advent browse --category bfs --max-lead 10m
advent browse show 2019/14
advent browse similar 2021/15
advent browse new --category grids --random
```

![Filtering by topic, inspecting a puzzle, finding lookalikes, and the interactive picker](docs/gifs/browse.gif)

`advent browse new` scaffolds the puzzle like any other day, so
`advent run --year 2019 --day 14 --save` works as usual. See
[docs/practice.md](docs/practice.md) for the metrics, categories, and how
similarity is scored.

## Inputs

Inputs are shared by every language in `inputs/<year>/` and downloaded from:

```text
https://adventofcode.com/<year>/day/<day>/input
```

Set `AOC_SESSION` to your AoC `session` cookie.

Example files can be committed. Puzzle inputs should not be committed.
