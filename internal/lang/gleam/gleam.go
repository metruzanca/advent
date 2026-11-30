package gleam

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"

	"github.com/metruzanca/advent/internal/fsutil"
	"github.com/metruzanca/advent/internal/lang"
	"github.com/metruzanca/advent/internal/paths"
)

type Adapter struct{}

func New() *Adapter { return &Adapter{} }

func (a *Adapter) Name() string { return "gleam" }

func (a *Adapter) Tool() lang.Tool {
	return lang.Tool{
		Default:     "gleam",
		Candidates:  []string{"gleam"},
		VersionArgs: []string{"--version"},
	}
}

const userGleamToml = `name = "advent"
version = "1.0.0"
target = "erlang"

[dependencies]
gleam_stdlib = ">= 0.44.0 and < 2.0.0"
`

const runtimeSource = `import gleam/io

@external(erlang, "advent_runtime_ffi", "read_stdin")
fn read_stdin() -> String

@external(erlang, "advent_runtime_ffi", "get_env")
fn get_env(name: String) -> String

@external(erlang, "advent_runtime_ffi", "format_answer")
fn format_answer(value: a) -> String

@external(erlang, "advent_runtime_ffi", "print_error")
fn print_error(message: String) -> Nil

@external(erlang, "advent_runtime_ffi", "exit")
fn exit(code: Int) -> Nil

@external(erlang, "advent_runtime_ffi", "monotonic_us")
fn monotonic_us() -> Int

@external(erlang, "advent_runtime_ffi", "emit_timing")
fn emit_timing(parse_ns: Int, solve_ns: Int) -> Nil

pub fn run(part1: fn(String) -> a, part2: fn(String) -> b) -> Nil {
  let input = read_stdin()
  let solve_start = monotonic_us()
  case get_env("ADVENT_PART") {
    "1" -> {
      let answer = part1(input)
      let elapsed = monotonic_us() - solve_start
      let solve_ns = elapsed * 1000
      emit_timing(-1, solve_ns)
      io.println(format_answer(answer))
    }
    "2" -> {
      let answer = part2(input)
      let elapsed = monotonic_us() - solve_start
      let solve_ns = elapsed * 1000
      emit_timing(-1, solve_ns)
      io.println(format_answer(answer))
    }
    _ -> {
      print_error("ADVENT_PART must be 1 or 2")
      exit(1)
    }
  }
}

pub fn run_parsed(
  parse: fn(String) -> parsed,
  part1: fn(parsed) -> a,
  part2: fn(parsed) -> b,
) -> Nil {
  let input = read_stdin()
  let parse_start = monotonic_us()
  let value = parse(input)
  let parse_elapsed = monotonic_us() - parse_start
  let parse_ns = parse_elapsed * 1000
  let solve_start = monotonic_us()
  case get_env("ADVENT_PART") {
    "1" -> {
      let answer = part1(value)
      let solve_elapsed = monotonic_us() - solve_start
      let solve_ns = solve_elapsed * 1000
      emit_timing(parse_ns, solve_ns)
      io.println(format_answer(answer))
    }
    "2" -> {
      let answer = part2(value)
      let solve_elapsed = monotonic_us() - solve_start
      let solve_ns = solve_elapsed * 1000
      emit_timing(parse_ns, solve_ns)
      io.println(format_answer(answer))
    }
    _ -> {
      print_error("ADVENT_PART must be 1 or 2")
      exit(1)
    }
  }
}
`

const ffiSource = `-module(advent_runtime_ffi).

-export([read_stdin/0, get_env/1, format_answer/1, print_error/1, exit/1, monotonic_us/0, emit_timing/2]).

read_stdin() ->
    ok = io:setopts(standard_io, [binary]),
    read_stdin([]).

read_stdin(Acc) ->
    case file:read(standard_io, 65536) of
        {ok, Bin} -> read_stdin([Bin | Acc]);
        eof -> iolist_to_binary(lists:reverse(Acc));
        {error, Reason} -> erlang:error(Reason)
    end.

get_env(Name) ->
    case os:getenv(binary_to_list(iolist_to_binary(Name))) of
        false -> <<>>;
        Value -> unicode:characters_to_binary(Value)
    end.

format_answer(Value) when is_binary(Value) ->
    Value;
format_answer(Value) when is_integer(Value) ->
    integer_to_binary(Value);
format_answer(Value) when is_float(Value) ->
    float_to_binary(Value, [compact, {decimals, 10}]);
format_answer(Value) when is_atom(Value) ->
    atom_to_binary(Value, utf8);
format_answer(Value) ->
    iolist_to_binary(io_lib:format("~p", [Value])).

print_error(Message) ->
    io:format(standard_error, "~ts~n", [Message]),
    nil.

exit(Code) ->
    erlang:halt(Code, [{flush, true}]).

monotonic_us() ->
    erlang:monotonic_time(microsecond).

emit_timing(ParseNs, SolveNs) ->
    case os:getenv("ADVENT_TIME") of
        "1" ->
            io:format(standard_error, "ADVENT_TIMING parse_ns=~p solve_ns=~p~n", [ParseNs, SolveNs]),
            nil;
        _ ->
            nil
    end.
`

const daySource = `pub fn part1(input: String) -> Int {
  let _ = input
  todo
}

pub fn part2(input: String) -> Int {
  let _ = input
  todo
}

// Optional parse step:
//
// pub fn parse(input: String) -> List(Int) {
//   input
//   |> string.split("\n")
//   |> list.map(int.parse)
//   // ...
// }
`

var parsePattern = regexp.MustCompile(`(?m)^\s*pub\s+fn\s+parse\s*\(`)

func (a *Adapter) Init(ctx context.Context, root, command string) (lang.ScaffoldResult, error) {
	var result lang.ScaffoldResult
	p := paths.New(root)
	if err := checkOldLayout(p); err != nil {
		return result, err
	}
	if err := os.MkdirAll(p.GleamSrcDir(), 0o755); err != nil {
		return result, err
	}

	created, err := fsutil.WriteIfMissing(p.GleamToml(), []byte(userGleamToml), 0o644)
	if err != nil {
		return result, err
	}
	result.Add(p.GleamToml(), created)

	created, err = fsutil.WriteIfMissing(filepath.Join(p.Gleam, ".gitignore"), []byte("/build/\n"), 0o644)
	if err != nil {
		return result, err
	}
	result.Add(filepath.Join(p.Gleam, ".gitignore"), created)

	created, err = lang.EnsureSupportGitignore(p)
	if err != nil {
		return result, err
	}
	result.Add(p.SupportGitignore(), created)

	if _, err := a.ensureSupportToml(p); err != nil {
		return result, err
	}
	changed, err := fsutil.WriteIfChanged(p.GleamRuntimeFile(), []byte(runtimeSource), 0o644)
	if err != nil {
		return result, err
	}
	result.Add(p.GleamRuntimeFile(), changed)

	changed, err = fsutil.WriteIfChanged(p.GleamRuntimeFFI(), []byte(ffiSource), 0o644)
	if err != nil {
		return result, err
	}
	result.Add(p.GleamRuntimeFFI(), changed)
	return result, nil
}

func checkOldLayout(p paths.Paths) error {
	if _, err := os.Stat(filepath.Join(p.GleamSrcDir(), "advent_runtime.gleam")); err == nil {
		return lang.ErrOldLayout
	}
	matches, _ := filepath.Glob(filepath.Join(p.GleamSrcDir(), "advent_runner_*.gleam"))
	if len(matches) > 0 {
		return lang.ErrOldLayout
	}
	return nil
}

func (a *Adapter) ensureSupportToml(p paths.Paths) (bool, error) {
	cfg, err := readGleamConfig(p.GleamToml())
	if err != nil {
		return false, err
	}
	source := fmt.Sprintf(`name = "advent_support_runner"
version = "1.0.0"
target = "erlang"

[dependencies]
%s = { path = "../../gleam" }
gleam_stdlib = %q
`, cfg.Name, cfg.stdlibConstraint())
	return fsutil.WriteIfChanged(p.GleamSupportToml(), []byte(source), 0o644)
}

type gleamConfig struct {
	Name         string         `toml:"name"`
	Dependencies map[string]any `toml:"dependencies"`
}

func readGleamConfig(path string) (gleamConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return gleamConfig{}, fmt.Errorf("read %s: %w", path, err)
	}
	var cfg gleamConfig
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return gleamConfig{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if cfg.Name == "" {
		return gleamConfig{}, fmt.Errorf("%s does not declare a project name", path)
	}
	return cfg, nil
}

func (c gleamConfig) stdlibConstraint() string {
	if value, ok := c.Dependencies["gleam_stdlib"].(string); ok && value != "" {
		return value
	}
	return ">= 0.44.0 and < 2.0.0"
}

func (a *Adapter) Scaffold(ctx context.Context, root string, year, day int, command string) (lang.ScaffoldResult, error) {
	result, err := a.Init(ctx, root, command)
	if err != nil {
		return result, err
	}
	p := paths.New(root)
	created, err := fsutil.WriteIfMissing(p.GleamDayFile(year, day), []byte(daySource), 0o644)
	if err != nil {
		return result, err
	}
	result.Add(p.GleamDayFile(year, day), created)

	if _, err := a.ensureSupportToml(p); err != nil {
		return result, err
	}
	changed, err := a.ensureRunner(p, year, day)
	if err != nil {
		return result, err
	}
	result.Add(p.GleamRunnerFile(year, day), changed)
	return result, nil
}

func (a *Adapter) ensureRunner(p paths.Paths, year, day int) (bool, error) {
	hasParse := false
	if data, err := os.ReadFile(p.GleamDayFile(year, day)); err == nil {
		hasParse = parsePattern.Match(data)
	} else if !os.IsNotExist(err) {
		return false, err
	}

	dayModule := p.GleamDayModule(year, day)
	alias := fmt.Sprintf("day_%02d", day)
	call := fmt.Sprintf("advent_runtime.run(%s.part1, %s.part2)", alias, alias)
	if hasParse {
		call = fmt.Sprintf("advent_runtime.run_parsed(%s.parse, %s.part1, %s.part2)", alias, alias, alias)
	}
	source := fmt.Sprintf(`// Code generated by advent. DO NOT EDIT.

import advent_runtime
import %s

pub fn main() {
  %s
}
`, dayModule, call)
	return fsutil.WriteIfChanged(p.GleamRunnerFile(year, day), []byte(source), 0o644)
}

func (a *Adapter) Prepare(ctx context.Context, root string, year, day int, command string) (lang.Prepared, error) {
	gleamCmd := lang.CommandOrDefault(command, "gleam")
	if _, err := exec.LookPath(gleamCmd); err != nil {
		return nil, &lang.MissingToolchainError{Tool: gleamCmd, Hint: "install Gleam from https://gleam.run/getting-started/installing/"}
	}
	p := paths.New(root)
	if err := checkOldLayout(p); err != nil {
		return nil, err
	}
	if _, err := os.Stat(p.GleamDayFile(year, day)); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("no Gleam solution for %d day %02d; run `advent new --lang gleam --year %d --day %d`", year, day, year, day)
		}
		return nil, err
	}
	if _, err := a.Init(ctx, root, gleamCmd); err != nil {
		return nil, err
	}
	if _, err := a.ensureSupportToml(p); err != nil {
		return nil, err
	}
	if _, err := a.ensureRunner(p, year, day); err != nil {
		return nil, err
	}
	if err := syncUserDeps(p); err != nil {
		return nil, err
	}

	cmd := exec.CommandContext(ctx, gleamCmd, "build", "--no-print-progress")
	cmd.Dir = p.GleamSupportDir()
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("gleam build failed for %d day %02d:\n%s", year, day, msg)
	}
	return &prepared{root: p.GleamSupportDir(), module: p.GleamRunnerModule(year, day), command: gleamCmd}, nil
}

// syncUserDeps invalidates the hidden runner manifest when the user's Gleam
// dependencies change, so gleam add keeps working normally.
func syncUserDeps(p paths.Paths) error {
	h := sha256.New()
	userToml, err := os.ReadFile(p.GleamToml())
	if err != nil {
		return err
	}
	h.Write(userToml)
	if manifest, err := os.ReadFile(p.GleamManifest()); err == nil {
		h.Write(manifest)
	} else if !os.IsNotExist(err) {
		return err
	}
	sum := fmt.Sprintf("%x\n", h.Sum(nil))
	current, err := os.ReadFile(p.GleamSupportHash())
	if err == nil && string(current) == sum {
		return nil
	}
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Remove(p.GleamSupportManifest()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return fsutil.WriteAtomic(p.GleamSupportHash(), []byte(sum), 0o644)
}

type prepared struct {
	root    string
	module  string
	command string
}

func (p *prepared) RunPart(ctx context.Context, part int, input []byte) (lang.RunResult, error) {
	cmd := exec.CommandContext(ctx, p.command, "run", "--no-print-progress", "-m", p.module)
	cmd.Dir = p.root
	cmd.Stdin = bytes.NewReader(input)
	cmd.Env = append(os.Environ(), "ADVENT_PART="+strconv.Itoa(part), "ADVENT_TIME=1")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	start := time.Now()
	err := cmd.Run()
	timing, cleanStderr := lang.ParseTiming(stderr.String())
	result := lang.RunResult{
		Stdout:   stdout.String(),
		Stderr:   cleanStderr,
		Duration: time.Since(start),
		Timing:   timing,
	}
	if err != nil {
		msg := strings.TrimSpace(cleanStderr)
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		if msg == "" {
			msg = err.Error()
		}
		return result, fmt.Errorf("%s", msg)
	}
	return result, nil
}

func (p *prepared) Close() error { return nil }

func (a *Adapter) WatchTargets(root string, year, day int) []string {
	p := paths.New(root)
	return []string{
		p.GleamSrcDir(),
		p.GleamToml(),
		p.GleamManifest(),
		p.GleamSupportSrcDir(),
		p.GleamSupportToml(),
	}
}
