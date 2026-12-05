# Adding a language

This guide lists every step needed to add a language to advent. It uses the
existing adapters (`go`, `gleam`, `js`, `cs`, `python`, `scala`) as reference
implementations.

A language is an adapter that knows four things:

1. which executables it can run with, and how to read their versions,
2. how to create its project and generated runner files,
3. how to create a day's solution file,
4. how to build and run one part of one day against a stream of input.

Everything else, inputs, examples, results, timing comparisons, and watch
mode, is shared by all languages.

## 1. The runtime contract

Every adapter communicates with the shared runner through this contract:

| Channel | Contract |
|---|---|
| stdin | The whole puzzle input (or example input), with trailing newlines removed. Read it to EOF. |
| `ADVENT_PART` | `1` or `2`. Reject anything else with a clear error. |
| `ADVENT_RUNS` | How many timed iterations to perform in one process. Default to 1 when unset, invalid, or below 1. |
| `ADVENT_TIME` | `1` when timings should be reported. |
| stderr | Anything you like: errors, progress, debug output. Optionally one `ADVENT_TIMING` line per run (see below). |
| stdout | Anything you like, with the answer as the final non-empty line. |
| exit code | `0` on success, non-zero on failure. |

The answer is the last non-empty line of stdout; empty stdout counts as a
failure. Everything else the process writes, on either stream, is forwarded to
the user as it is produced, so `io.println`, `console.log`, `fmt.Println`,
`Console.WriteLine`, and friends all work for debugging. `advent run --save`
stores only that final stdout line.

Output is shown with a `│` gutter, one line behind for stdout because the
newest line is held back as the answer candidate. Lines are forwarded exactly
as written, including any ANSI color.

### Timing marker

When `ADVENT_TIME=1`, the process prints one line per run to stderr:

```text
ADVENT_TIMING parse_ns=<int> solve_ns=<int>
```

- `parse_ns=-1` when there is no `Parse` step.
- `parse_ns` covers only the parse call.
- `solve_ns` covers only the part call, not process startup or input reading.

Do the repetition inside the process: read stdin once, resolve `ADVENT_PART`
once, then repeat parse and the part `ADVENT_RUNS` times. Re-parse on every
iteration so a part that mutates its input sees fresh data. Print the answer
once after the last run. Emitting one marker per run lets the shared runner
discard the slowest sample and average the rest, while keeping every run in the
same interpreter so engines with a JIT can warm up.

`lang.ParseTiming` strips these lines from stderr and turns them into a
`lang.Timing` whose `Parse` and `Solve` values are those averages.

## 2. The adapter interface

Defined in `internal/lang/adapter.go`:

```go
type Adapter interface {
	Name() string

	// Tool describes the executables this language can run with.
	Tool() Tool

	// Init creates the language project and generated runtime files.
	Init(ctx context.Context, root, command string) (ScaffoldResult, error)

	// Scaffold creates the files for a specific day without touching existing
	// user solution files.
	Scaffold(ctx context.Context, root string, year, day int, command string) (ScaffoldResult, error)

	// Prepare builds whatever is needed to run a day.
	Prepare(ctx context.Context, root string, year, day int, command string) (Prepared, error)

	// WatchTargets returns files or directories whose changes should trigger a
	// rerun of this language.
	WatchTargets(root string, year, day int) []string
}

type Tool struct {
	Default        string   // used when advent.toml has no [<lang>] cmd
	Candidates     []string // executable names looked up on PATH, in order
	VersionArgs    []string // arguments that print the version
	MinimumVersion string   // optional, for example "3.9"
}

type RunOptions struct {
	Stdout io.Writer // receives stdout as it is produced
	Stderr io.Writer // receives stderr as it is produced
	Runs   int       // timed iterations in one process; 0 or 1 means once
}

type Prepared interface {
	RunPart(ctx context.Context, part int, input []byte, out RunOptions) (RunResult, error)
	Close() error
}
```

Rules every adapter must follow:

- `Init` is idempotent and must not require the language toolchain. Missing
  `go`, `dotnet`, etc. is reported in `Prepare`, as
  `&lang.MissingToolchainError{Tool: ..., Hint: ...}`.
- `command` is the executable chosen in `advent.toml`, possibly empty. Resolve
  it with `lang.CommandOrDefault(command, "<default>")` and use it for every
  build and run command. Never hardcode the executable once `Tool()` exists.
- `Tool()` advertises the executables `advent init` can offer. `Candidates`
  should include every reasonable name on PATH and `MinimumVersion` should
  hide versions your runtime cannot support.
- `Init` never overwrites user-owned files. Use `fsutil.WriteIfMissing` for
  project files and solution templates, `fsutil.WriteIfChanged` only for
  generated files.
- `Scaffold` calls `Init`, then creates the day's solution with
  `WriteIfMissing`, then regenerates day-specific runner code.
- All generated code lives under `.advent/<lang>/`. Call
  `lang.EnsureSupportGitignore(p)` from `Init` so the hidden directory stays
  out of git.
- Never write a generated file into the user's language directory. If you need
  a separate project to invoke user code, keep it in `.advent/` and reference
  the user's project (see section 3.2).
- If an older advent version used a visible runtime layout, detect it in
  `Init` and return `lang.ErrOldLayout` instead of mixing layouts.
- Always run the solution through `lang.Exec(cmd, input, out)`. It captures both
  streams, forwards them to `out`, parses the timing marker, and builds the
  error message, so every language behaves the same. Set `cmd.Dir` and `cmd.Env`
  before calling it, and do not set `cmd.Stdout`, `cmd.Stderr`, or `cmd.Stdin`.
- Put `ADVENT_PART`, `ADVENT_TIME=1`, and
  `ADVENT_RUNS=lang.RunsOrDefault(out.Runs)` in `cmd.Env`. The generated runtime
  must perform every timed iteration inside one process; do not launch a
  subprocess per run.
- `Prepare` verifies the toolchain and the day file, builds what is needed,
  and returns a `Prepared`. The input is not passed to `Prepare`; it arrives
  in `RunPart`.
- `Close` releases anything created by `Prepare`, for example a temporary
  build directory. Long-lived build caches can be left in place.
- `WatchTargets` returns user source paths and generated source files only.
  Never return build output directories such as `bin/`, `obj/`, `build/`, or
  `target/`; watching them makes watch mode rerun in a loop.

## 3. Step-by-step

Use a lowercase directory and package name matching the adapter's
`Name()`, for example `internal/lang/csharp` for `cs`. Below, `<lang>` is the
adapter name, `<Lang>` is the Go package name.

### 3.1 Add paths

In `internal/paths/paths.go`:

1. Add a root field to `Paths` and set it in `New`:

   ```go
   type Paths struct {
       Root  string
       // ...
       Cs    string
   }

   func New(root string) Paths {
       return Paths{
           Root:  root,
           // ...
           Cs:    filepath.Join(root, "cs"),
       }
   }
   ```

2. Add helpers for the day file, project files, and hidden support files.
   Follow the existing naming style: `CsDayFile`, `CsProjectFile`,
   `CsRunnerDir`, `CsRunnerProjectFile`, and so on.
3. Add the language to `LanguageRoot`:

   ```go
   case "cs":
       return p.Cs
   ```

### 3.2 Implement the adapter

Create `internal/lang/<lang>/<lang>.go` with an `Adapter` that satisfies the
interface. A skeleton:

```go
package mylang

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"

	"github.com/metruzanca/advent/internal/fsutil"
	"github.com/metruzanca/advent/internal/lang"
	"github.com/metruzanca/advent/internal/paths"
)

type Adapter struct{}

func New() *Adapter { return &Adapter{} }

func (a *Adapter) Name() string { return "mylang" }

func (a *Adapter) Tool() lang.Tool {
	return lang.Tool{
		Default:     "mylang",
		Candidates:  []string{"mylang", "mylang-next"},
		VersionArgs: []string{"--version"},
	}
}

func (a *Adapter) Init(ctx context.Context, root, command string) (lang.ScaffoldResult, error) {
	var result lang.ScaffoldResult
	p := paths.New(root)
	// Write project files with fsutil.WriteIfMissing, generated files with
	// fsutil.WriteIfChanged, record each with result.Add(path, changed).
	// Call lang.EnsureSupportGitignore(p).
	return result, nil
}

func (a *Adapter) Scaffold(ctx context.Context, root string, year, day int, command string) (lang.ScaffoldResult, error) {
	result, err := a.Init(ctx, root, command)
	if err != nil {
		return result, err
	}
	p := paths.New(root)
	created, err := fsutil.WriteIfMissing(p.MyLangDayFile(year, day), []byte(daySource), 0o644)
	if err != nil {
		return result, err
	}
	result.Add(p.MyLangDayFile(year, day), created)
	// Regenerate day-specific runner code.
	return result, nil
}

func (a *Adapter) Prepare(ctx context.Context, root string, year, day int, command string) (lang.Prepared, error) {
	mylangCmd := lang.CommandOrDefault(command, "mylang")
	if _, err := exec.LookPath(mylangCmd); err != nil {
		return nil, &lang.MissingToolchainError{Tool: mylangCmd, Hint: "install it from ..."}
	}
	p := paths.New(root)
	if _, err := os.Stat(p.MyLangDayFile(year, day)); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("no MyLang solution for %d day %02d; run `advent new --lang mylang --year %d --day %d`", year, day, year, day)
		}
		return nil, err
	}
	// Build here with mylangCmd, with ctx and captured stdout/stderr.
	return &prepared{command: mylangCmd /* ... */}, nil
}

type prepared struct {
	root    string
	command string
	// ...
}

func (p *prepared) RunPart(ctx context.Context, part int, input []byte, out lang.RunOptions) (lang.RunResult, error) {
	cmd := exec.CommandContext(ctx, p.command /* , args... */)
	cmd.Dir = p.root
	cmd.Env = append(os.Environ(),
		"ADVENT_PART="+strconv.Itoa(part),
		"ADVENT_TIME=1",
		"ADVENT_RUNS="+strconv.Itoa(lang.RunsOrDefault(out.Runs)),
	)
	return lang.Exec(cmd, input, out)
}

func (p *prepared) Close() error { return nil }

func (a *Adapter) WatchTargets(root string, year, day int) []string {
	p := paths.New(root)
	return []string{p.MyLangSourceDir(year), p.MyLangProjectFile()}
}
```

Copy the error handling style from an existing adapter: capture stdout and
stderr into buffers, prefer stderr for build and run failures, and keep the
`RunPart` error free of the timing marker.

#### Hidden runner strategies

Some toolchains need a separate entry point that imports the user's solution.
The existing adapters cover five patterns:

| Language | Pattern |
|---|---|
| Go | Hidden module in `.advent/go` with a `replace` of the user's module, one `main` package per day under `cmd/<year>_<day>`. |
| Gleam | Hidden Gleam project in `.advent/gleam` with a path dependency on the user's project, one generated module per day. |
| JavaScript | No separate project: a hidden `.mjs` runtime imports the user's day file by path. |
| C# | Hidden console project in `.advent/cs/runner` with a `ProjectReference` to the user's class library. `Program.cs` is regenerated per day, then the built DLL is executed with `dotnet <dll>`. |
| Python | No separate project: a hidden `.py` runtime inserts the user's `python/` directory on `sys.path`, imports the day module, and reads stdin. |
| Scala | No separate project: a hidden Scala CLI runtime file in `.advent/scala` is compiled with the user's `scala/src` tree; the runtime finds the day object and optional `parse` method by reflection. |

Pick the simplest pattern that works for the toolchain. Prefer detecting the
`Parse` step at runtime (JavaScript, C#, and Python use duck typing or
reflection) over parsing user source, because parsing breaks as soon as a user
writes unusual syntax.

Build outputs and toolchain caches should live outside the user's source
tree, either in `.advent/` or a temporary directory removed by `Close`.

### 3.3 Describe the executable

`Tool()` drives `advent init`. The command chosen by the user is stored in
`advent.toml`:

```toml
[mylang]
cmd = 'mylang-next'
```

`internal/toolchain` then looks up each candidate on PATH, runs
`VersionArgs`, drops versions below `MinimumVersion`, deduplicates binaries
that resolve to the same path, and shows a `huh` select when more than one is
available. In non-interactive runs it keeps the configured command or picks
the first candidate, so tests and CI never prompt.

List multiple candidates when the language has interchangeable runtimes, like
JavaScript's `node`, `bun`, and `deno`. A candidate's basename can select
different CLI arguments in `RunPart` if a runtime needs flags.

### 3.4 Register the adapter

In `internal/lang/registry/registry.go`, import the package and append the
adapter:

```go
adapters := []lang.Adapter{
    golang.New(),
    gleam.New(),
    javascript.New(),
    csharp.New(),
    python.New(),
    scala.New(),
    mylang.New(),
}
```

### 3.5 Add the language name and aliases

In `internal/config/config.go`:

1. `NormalizeLanguage` maps aliases to the canonical short name. Update
   `KnownLanguage` and the `ValidateLanguage` error text:

   ```go
   case "mylang", "ml":
       return "mylang"
   ```

   ```go
   case "go", "gleam", "js", "cs", "python", "scala", "mylang":
       return true
   ```

   ```go
   return fmt.Errorf("unsupported language %q (expected go, gleam, js, cs, python, scala, or mylang)", name)
   ```

2. Update the "no languages initialized" error in `ResolveLanguages` so it
   lists the new name:

   ```go
   errors.New("no languages initialized; run `advent init <go|gleam|js|cs|python|scala|mylang>` first")
   ```

Add a small test in `internal/config/config_test.go` for each alias.

The `[<lang>] cmd` setting needs no per-language code: `parseTools` reads
every known language table, `Config.Command` returns it, and `Save` rewrites
the tables. Just make sure `KnownLanguage` includes the new name.

### 3.6 Update CLI strings

- `cmd/init.go`: the `Use` string, for example
  `init <go|gleam|js|cs|python|scala|mylang>`.
- `cmd/root.go`: the root command's `Short` description and the
  `advent.toml not found` error message, which repeats the `init` list.

The rest of `advent init` is generic: it discovers `Tool().Candidates`, shows
versions with `huh` when several are installed, and stores the choice with
`cfg.SetCommand`.

### 3.7 Teach the runner about the day file

`Runner.Scaffold` prints `kept` when a solution file already exists. That
requires the path comparison in `internal/runner/runner.go`:

```go
case "mylang":
    return path == p.MyLangDayFile(target.Year, target.Day)
```

Without this, a rerun of `advent new` still works, but it stays silent about
the untouched file.

### 3.8 Handle watch mode

Add build output directory names to the skip list in
`internal/watch/watch.go` (`addRecursive`) if the toolchain creates them
inside a watched directory:

```go
case ".git", ".metals", ".scala-build", ".venv", "__pycache__", "bin", "build", "node_modules", "obj", "target", "venv":
```

If generated runner code lives inside a directory that also holds build
output, return the generated files themselves from `WatchTargets` instead of
the directory, so advent does not react to its own build.

### 3.9 Write tests

Add `internal/lang/<lang>/<lang>_test.go` with:

- An init and scaffold test: required files exist, generated code stays under
  `.advent`, and the visible runtime does not exist.
- An old layout test if applicable.
- Tests for any custom project handling, for example preserving a user's
  target framework or rejecting an incompatible project type.
- A `Tool()` test or an `internal/toolchain` test with fake executables on
  `PATH`, covering version parsing and minimum-version filtering.
- Integration tests for `Prepare` and `RunPart`, one with `Parse` and one
  without, asserting the answer and the timing marker. Pass the detected
  executable as the `command` argument and skip when the toolchain is
  unavailable:

  ```go
  func requireTool(t *testing.T) {
      t.Helper()
      if _, err := exec.LookPath("mylang"); err != nil {
          t.Skip("mylang is not installed")
      }
  }
  ```

Also update `internal/paths/paths_test.go` so a support path for the new
language is asserted to be inside `.advent`.

Integration tests must not depend on network access. Scaffold a temp project
with `t.TempDir()` and write the solution file directly.

### 3.10 Update the README

- Add the language to the intro and the "Currently supports" list.
- Add a solution file example showing `Part1`, `Part2`, and an optional
  `Parse`, using the language's real casing conventions.
- Mention how answers are formatted if the language can return more than a
  string.
- If the language has interchangeable runtimes, document how to set
  `[<lang>] cmd` and what `advent init` picks.

## 4. Manual verification

Run this against a scratch directory:

```sh
go build -o /tmp/advent .
cd "$(mktemp -d)"
/tmp/advent init mylang
/tmp/advent new --year 2024 --day 1
# Edit the generated solution so part 1 and part 2 return something.
cat > inputs/2024/01.examples.toml <<'EOF'
[part1]
examples = [
  """
1
2
3
""",
]
answers = [""]
EOF
/tmp/advent run --year 2024 --day 1 --example --time
/tmp/advent run --year 2024 --day 1 --example --lang mylang
/tmp/advent run --year 2024 --day 1 --save
/tmp/advent run --year 2024 --day 1
/tmp/advent run --year 2024 --day 1 --watch
```

Check that:

- `init` works without the toolchain installed; only `run` and `new` builds
  need it.
- `init` with several installed runtimes shows their versions and stores the
  selection as `[<lang>] cmd` in `advent.toml`.
- `new` prints `wrote` once and `kept` on the second run.
- `--example` reads `inputs/<year>/<day>.examples.toml`.
- `--time` shows one parse line (only if `Parse` exists) and per-part times averaged over the five runs.
- `--save` writes results to `advent.toml` and the next run prints a match.
- `--watch` reruns on solution edits and does not loop on build output.

Finally run the whole suite:

```sh
gofmt -l .
go vet ./...
go test ./...
```

## 5. Checklist

- [ ] `internal/paths/paths.go`: root field, helpers, `LanguageRoot`
- [ ] `internal/lang/<lang>/<lang>.go`: adapter with `Name`, `Tool`, `Init`,
      `Scaffold`, `Prepare`, `WatchTargets`, and `Prepared`
- [ ] `internal/lang/registry/registry.go`: adapter registered
- [ ] `internal/config/config.go`: normalization, known language, error text
- [ ] `cmd/init.go` and `cmd/root.go`: CLI strings
- [ ] `internal/runner/runner.go`: `isDayFile` case
- [ ] `internal/watch/watch.go`: build directories skipped if needed
- [ ] `internal/lang/<lang>/<lang>_test.go`: init, scaffold, integration tests
- [ ] `internal/toolchain/toolchain_test.go`: discovery/version tests if needed
- [ ] `internal/paths/paths_test.go`: support path assertion
- [ ] `README.md`: language list, solution example, and `cmd` docs
- [ ] `gofmt -l .`, `go vet ./...`, `go test ./...` all clean
