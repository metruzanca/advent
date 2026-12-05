# advent

A language agnostic Advent of Code runner and generator for Go, Gleam, JavaScript, C#, Python, and Scala. Inspired by [gladvent](https://github.com/TanklesXL/gladvent).

## Features
- Currently supports: Go, Gleam, JavaScript, C#, Python, Scala
- All standard language tooling e.g. lsp and packages works as normal
- Handles project scaffolding so you can get started as soon as new day drops
- Scaffolded parts show up as `todo` instead of a runtime error until you implement them
- Shared input files and automatic fetching from AoC if `AOC_COOKIE` env var is set
- Both parts as functions with optional `parse` function to handle input transformation shared across parts
- Watch mode via `--watch` for fast iteration
- Run part-specific examples from `examples.toml` with `--example` to help with troubleshooting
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

Scala:

```scala
package aoc2024

object Day01 {
  // Optional
  // def parse(input: String): Seq[String] = input.linesIterator.toSeq

  def part1(input: String): Any = throw new NotImplementedError("part 1")
  def part2(input: String): Any = throw new NotImplementedError("part 2")
}
```

Scala days live in `scala/src/aoc<year>/Day<dd>.scala` and run through [Scala CLI](https://scala-cli.virtuslab.org/). Put the Scala version and dependencies in `scala/project.scala` with Scala CLI directives, for example `//> using dep com.lihaoyi::os-lib:0.11.10`. Parts may return any value; it is printed with `toString`. When `parse` is present, the part parameter types must match its return type.

## Example inputs

Examples live in `inputs/<year>/<dd>.examples.toml`. `advent new` creates the file with separate part tables:

```toml
[part1]
examples = [
  "one-line example",
  """
multi
line
""",
]
answers = ["6", "9"]

[part2]
examples = ["example for part 2"]
answers = ["10"]
```

Part 1 examples run only against part 1, then part 2 examples run only against part 2. `examples` and `answers` are parallel arrays, so the answer at each position belongs to the example at the same position. An empty answer skips the assertion for that example. Runs are labeled with the file, part, and 1-based index.

`advent run --example --save` writes successful answers back into `examples.toml`. Comments in that file are not preserved when it is rewritten.

## Saved results

`--save` stores puzzle answers in `advent.toml`, and every language shares them:

```toml
[results.2024]
1 = { part1 = '123', part2 = '456' }
```

Example answers stay in `examples.toml`. Timings saved with `--time` stay per language:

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

Without a `cmd` advent uses the language default (`go`, `gleam`, `node`, `dotnet`, `python3`, `scala-cli`). Node, Bun, and Deno are all supported for JavaScript; Bun and Deno are invoked with the flags they need. For Python, discovery only offers 3.9 and newer. Scala runs through Scala CLI, which provides both the `scala-cli` and `scala` launchers on some installs; a legacy Scala 2 `scala` runner is rejected with a hint to install Scala CLI.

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

`examples.toml` files can be committed. Puzzle inputs should not be committed.
