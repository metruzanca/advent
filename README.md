# advent

A language agnostic Advent of Code runner and generator for Go, Gleam, and JavaScript.

`advent` owns the boring parts: project layout, shared input files, downloading puzzle input, running your solutions, and watching for changes. You own the solution files.

Inspired by [gladvent](https://github.com/TanklesXL/gladvent).

## Requirements

`advent` does not install or bundle language toolchains. Install the ones you use:

- Go
- Gleam with the Erlang target
- Node.js for JavaScript

The released binaries are built with goreleaser for Linux, macOS, and Windows on amd64 and arm64.

## Install

```sh
go install github.com/metruzanca/advent@latest
```

Or download a binary from the GitHub releases page.

## Quick start

```sh
mkdir aoc
cd aoc

advent init go
advent init gleam
advent init js

# The first init sets default_language to "go".
export AOC_SESSION="your session cookie"
advent new
advent run
```

These commands use the default language. Add `--lang gleam,js` to scaffold or run the others.

If `AOC_SESSION` is not set, `advent new` creates an empty input file so you can paste the puzzle input yourself.

## Commands

### `advent init <go|gleam|js>`

Creates `advent.toml`, initializes the language project, and adds the language to the config. Run it again for each language you want. It is idempotent. The first language initialized becomes `default_language`.

### `advent new`

Creates the current day's solution files and shared input files.

- In December it defaults to today. Otherwise pass `--day`.
- `--year` defaults to the current year.
- Without `--lang`, uses `default_language` from `advent.toml`.
- `--lang go,js` selects multiple languages explicitly and overrides the default.
- Existing solution files are never overwritten.
- Existing non-empty input files are never overwritten.
- If the input file is missing or empty and `AOC_SESSION` is set, the puzzle input is downloaded.
- An empty example input file is created if missing.

### `advent run`

Runs the selected day.

- Same `--lang`, `--day`, and `--year` flags as `new`.
- Without `--lang`, runs `default_language` from `advent.toml`.
- `--example` runs `inputs/<year>/<day>.example.txt` instead of the puzzle input.
- `--watch` watches the selected language source folders and the input file, then reruns on changes.
- `--save` writes successful part results to `advent.toml`. It cannot be combined with `--example` or `--watch`.

### `advent version`

Prints the release version, commit, build date, and Go version. A plain `advent --version` prints the short version.

## Terminal color

Command output uses color when stdout or stderr is a terminal. Piped output is plain by default.

```sh
advent run                     # auto
advent run --color=always      # force color, even when piped
advent run --color=never       # disable color
NO_COLOR=1 advent run          # disable automatic color
CLICOLOR_FORCE=1 advent run    # force automatic color
```

Answers and file paths are not styled, so copying them from the terminal does not include ANSI escapes. `--color=always` overrides `NO_COLOR`.

## Layout

```text
advent.toml
inputs/
  2024/
    01.txt
    01.example.txt
.advent/                    # generated, ignored, safe to delete
  .gitignore
  go/
    go.mod
    go.sum
    aocrun/aocrun.go
    cmd/2024_01/main.go
  gleam/
    gleam.toml
    manifest.toml
    build/
    src/
      advent_runtime.gleam
      advent_runtime_ffi.erl
      advent_runner_2024_01.gleam
  js/
    advent_runtime.mjs
go/
  go.mod
  go.sum
  aoc2024/day01/solution.go
gleam/
  gleam.toml
  manifest.toml
  build/
  src/aoc_2024/day_01.gleam
js/
  package.json
  package-lock.json
  .gitignore
  aoc2024/day01.js
```

`advent.toml` stores project metadata:

```toml
version = 1
languages = ['go', 'gleam', 'js']
default_language = 'go'
```

The first language initialized sets `default_language`. Edit the file directly to change it. Set `default_language` to a language that is present in `languages`.

Input files live in one shared place and are passed to every language. Solution files are yours. Everything under `.advent/` is generated runner code, including the language runtimes and entrypoints. It is hidden from normal project browsing and ignored by git.

## Installing packages

Install language packages through the normal language tools. The hidden runner consumes the visible project manifests, so no extra steps are needed.

```sh
(cd go && go get example.com/some/package)
(cd gleam && gleam add some_package)
(cd js && npm install some-package)
```

The next `advent run` picks up the change. Local `replace` directives in `go/go.mod` are copied into the hidden runner module so local dependencies behave the same way they do in `go/`.

## Day file contract

Each day file has two required exports and one optional export:

- `part1`
- `part2`
- `parse` (optional)

Without `parse`, the raw input string is passed to both parts. With `parse`, the raw string is passed to `parse` and its return value is passed to both parts.

### Go

```go
package day01

func Part1(input string) int { panic("not implemented") }
func Part2(input string) int { panic("not implemented") }
```

With parse:

```go
package day01

import "strings"

func Parse(input string) []string {
    return strings.Fields(input)
}

func Part1(lines []string) int { /* ... */ }
func Part2(lines []string) int { /* ... */ }
```

`Parse` may return a value or `(value, error)`. The generated runner under `.advent/go` detects the signature and uses the matching runtime helper. Types are inferred with generics, so user code has no `any` casts.

`Parse` may live in any non-test Go file in the day package. The day package is a normal package, not `package main`, so the generated runner can import it. Use `advent run` instead of `go run .` inside a day folder.

### Gleam

```gleam
pub fn part1(input: String) -> Int { todo }
pub fn part2(input: String) -> Int { todo }
```

With parse:

```gleam
pub fn parse(input: String) -> List(Int) {
  input
  |> string.trim()
  |> string.split("\n")
  |> list.map(int.parse)
  // ...
}

pub fn part1(input: List(Int)) -> Int { /* ... */ }
pub fn part2(input: List(Int)) -> Int { /* ... */ }
```

The runner lives in `.advent/gleam` as a separate Gleam project with a path dependency on your visible project. It detects `pub fn parse` in the day file. Your visible Gleam project stays a normal package, so LSP and package installation work as usual.

### JavaScript

```js
export function part1(input) { throw new Error("not implemented"); }
export function part2(input) { throw new Error("not implemented"); }
```

With parse:

```js
export function parse(input) {
  return input.trim().split("\n").map(Number);
}

export function part1(lines) { /* ... */ }
export function part2(lines) { /* ... */ }
```

The runtime lives in `.advent/js` and detects an exported `parse` function at load time. Node resolves imports from your day file relative to `js/`, so `npm install` packages resolve normally from `js/node_modules`.

## Saving results

Use `advent run --save` to record the results of a run in `advent.toml`:

```toml
[results.2024.go]
1 = { part1 = '123', part2 = '456' }

[results.2024.js]
1 = { part1 = '123' }
```

Results are keyed by year, language, and day, then stored as strings so the exact output is preserved. Each successful part is saved independently. If part 2 fails, part 1 is still saved, and the other way around. Previously saved values for parts that failed or were not run are left alone. Other days and languages are never removed. Saving records the values; it does not compare later runs against them.

A run still exits nonzero if any selected part failed, even when other parts were saved successfully.

## How a run works

The runner reads the input file once and passes the same bytes to each selected language. Each part runs in its own child process so a panic or crash in part 1 does not prevent part 2 from running. As a result, an optional `parse` function runs once per part, so twice per run.

Everything under `.advent/` is generated and may be rewritten or deleted by `advent`; edit the solution files instead. Use `advent run` rather than invoking the language toolchain directly after adding or removing `parse`, so the generated entrypoint is refreshed.

## Inputs and `AOC_SESSION`

`advent` downloads puzzle input from:

```text
https://adventofcode.com/<year>/day/<day>/input
```

Set `AOC_SESSION` to the value of your Advent of Code `session` cookie. The tool accepts either the raw token or `session=<token>`.

Puzzle inputs are personal. Do not commit them. Consider adding `inputs/` to `.gitignore`.

## Development

```sh
go test ./...
go vet ./...
go build ./...
```

Gleam integration tests are opt in:

```sh
ADVENT_INTEGRATION=1 go test ./internal/lang/gleam -run TestRunIntegration
```

Build a local release snapshot:

```sh
goreleaser build --snapshot --clean
```

The release workflow builds tagged versions and verifies that the binary reports the tag version, not `dev`.
