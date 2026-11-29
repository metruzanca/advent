package gleam

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/metruzanca/advent/internal/fsutil"
	"github.com/metruzanca/advent/internal/lang"
	"github.com/metruzanca/advent/internal/paths"
)

type Adapter struct{}

func New() *Adapter { return &Adapter{} }

func (a *Adapter) Name() string { return "gleam" }

const gleamToml = `name = "advent"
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

pub fn run(part1: fn(String) -> a, part2: fn(String) -> b) -> Nil {
  let input = read_stdin()
  case get_env("ADVENT_PART") {
    "1" -> io.println(format_answer(part1(input)))
    "2" -> io.println(format_answer(part2(input)))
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
  let value = parse(read_stdin())
  case get_env("ADVENT_PART") {
    "1" -> io.println(format_answer(part1(value)))
    "2" -> io.println(format_answer(part2(value)))
    _ -> {
      print_error("ADVENT_PART must be 1 or 2")
      exit(1)
    }
  }
}
`

const ffiSource = `-module(advent_runtime_ffi).

-export([read_stdin/0, get_env/1, format_answer/1, print_error/1, exit/1]).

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

func (a *Adapter) Init(ctx context.Context, root string) (lang.ScaffoldResult, error) {
	var result lang.ScaffoldResult
	p := paths.New(root)
	if err := os.MkdirAll(filepath.Join(p.Gleam, "src"), 0o755); err != nil {
		return result, err
	}
	created, err := fsutil.WriteIfMissing(p.GleamToml(), []byte(gleamToml), 0o644)
	if err != nil {
		return result, err
	}
	result.Add(p.GleamToml(), created)

	created, err = fsutil.WriteIfMissing(p.GleamRuntimeFile(), []byte(runtimeSource), 0o644)
	if err != nil {
		return result, err
	}
	result.Add(p.GleamRuntimeFile(), created)

	created, err = fsutil.WriteIfMissing(p.GleamRuntimeFFI(), []byte(ffiSource), 0o644)
	if err != nil {
		return result, err
	}
	result.Add(p.GleamRuntimeFFI(), created)

	created, err = fsutil.WriteIfMissing(filepath.Join(p.Gleam, ".gitignore"), []byte("/build/\n"), 0o644)
	if err != nil {
		return result, err
	}
	result.Add(filepath.Join(p.Gleam, ".gitignore"), created)
	return result, nil
}

func (a *Adapter) Scaffold(ctx context.Context, root string, year, day int) (lang.ScaffoldResult, error) {
	result, err := a.Init(ctx, root)
	if err != nil {
		return result, err
	}
	p := paths.New(root)
	created, err := fsutil.WriteIfMissing(p.GleamDayFile(year, day), []byte(daySource), 0o644)
	if err != nil {
		return result, err
	}
	result.Add(p.GleamDayFile(year, day), created)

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

func (a *Adapter) Prepare(ctx context.Context, root string, year, day int) (lang.Prepared, error) {
	if _, err := exec.LookPath("gleam"); err != nil {
		return nil, &lang.MissingToolchainError{Tool: "gleam", Hint: "install Gleam from https://gleam.run/getting-started/installing/"}
	}
	p := paths.New(root)
	if _, err := os.Stat(p.GleamDayFile(year, day)); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("no Gleam solution for %d day %02d; run `advent new --lang gleam --year %d --day %d`", year, day, year, day)
		}
		return nil, err
	}
	if _, err := a.Init(ctx, root); err != nil {
		return nil, err
	}
	if _, err := a.ensureRunner(p, year, day); err != nil {
		return nil, err
	}

	cmd := exec.CommandContext(ctx, "gleam", "build", "--no-print-progress")
	cmd.Dir = p.Gleam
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
	return &prepared{root: p.Gleam, module: p.GleamRunnerModule(year, day)}, nil
}

type prepared struct {
	root   string
	module string
}

func (p *prepared) RunPart(ctx context.Context, part int, input []byte) (lang.RunResult, error) {
	cmd := exec.CommandContext(ctx, "gleam", "run", "--no-print-progress", "-m", p.module)
	cmd.Dir = p.root
	cmd.Stdin = bytes.NewReader(input)
	cmd.Env = append(os.Environ(), "ADVENT_PART="+strconv.Itoa(part))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	start := time.Now()
	err := cmd.Run()
	result := lang.RunResult{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		Duration: time.Since(start),
	}
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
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
	}
}
