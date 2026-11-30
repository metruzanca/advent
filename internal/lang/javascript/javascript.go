package javascript

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/metruzanca/advent/internal/fsutil"
	"github.com/metruzanca/advent/internal/lang"
	"github.com/metruzanca/advent/internal/paths"
)

type Adapter struct{}

func New() *Adapter { return &Adapter{} }

func (a *Adapter) Name() string { return "js" }

func (a *Adapter) Tool() lang.Tool {
	return lang.Tool{
		Default:     "node",
		Candidates:  []string{"node", "bun", "deno"},
		VersionArgs: []string{"--version"},
	}
}

const runtimeSource = `import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";

const [dayFile, part] = process.argv.slice(2);
if (!dayFile) {
  console.error("usage: node advent_runtime.mjs <day-file> <1|2>");
  process.exit(2);
}
if (part !== "1" && part !== "2") {
  console.error("part must be 1 or 2");
  process.exit(2);
}

const input = readFileSync(0, "utf8");
const moduleURL = pathToFileURL(resolve(dayFile)).href;
const mod = await import(moduleURL);
const hasParse = typeof mod.parse === "function";
const parse = hasParse ? mod.parse : (value) => value;
const fn = part === "1" ? mod.part1 : mod.part2;

if (typeof fn !== "function") {
  console.error("day file does not export part" + part);
  process.exit(2);
}

try {
  const parseStart = process.hrtime.bigint();
  const value = hasParse ? await parse(input) : input;
  const solveStart = process.hrtime.bigint();
  const result = await fn(value);
  const solveEnd = process.hrtime.bigint();
  if (process.env.ADVENT_TIME === "1") {
    const parseNs = hasParse ? (solveStart - parseStart).toString() : "-1";
    const solveNs = (solveEnd - solveStart).toString();
    console.error("ADVENT_TIMING parse_ns=" + parseNs + " solve_ns=" + solveNs);
  }
  if (result === undefined) {
    console.error("part" + part + " returned undefined");
    process.exit(1);
  }
  console.log(String(result));
} catch (error) {
  console.error(error && error.stack ? error.stack : String(error));
  process.exit(1);
}
`

const daySource = `export function part1(input) {
  throw new Error("part 1 not implemented");
}

export function part2(input) {
  throw new Error("part 2 not implemented");
}

// Optional parse step:
//
// export function parse(input) {
//   return input.split("\n").map(Number);
// }
`

func (a *Adapter) Init(ctx context.Context, root, command string) (lang.ScaffoldResult, error) {
	var result lang.ScaffoldResult
	p := paths.New(root)
	if _, err := os.Stat(filepath.Join(p.JS, "advent_runtime.mjs")); err == nil {
		return result, lang.ErrOldLayout
	}
	if err := os.MkdirAll(p.JS, 0o755); err != nil {
		return result, err
	}

	created, err := ensurePackageJSON(p.JSPackageFile())
	if err != nil {
		return result, err
	}
	result.Add(p.JSPackageFile(), created)

	created, err = fsutil.WriteIfMissing(filepath.Join(p.JS, ".gitignore"), []byte("/node_modules/\n"), 0o644)
	if err != nil {
		return result, err
	}
	result.Add(filepath.Join(p.JS, ".gitignore"), created)

	created, err = lang.EnsureSupportGitignore(p)
	if err != nil {
		return result, err
	}
	result.Add(p.SupportGitignore(), created)

	changed, err := fsutil.WriteIfChanged(p.JSRuntimeFile(), []byte(runtimeSource), 0o644)
	if err != nil {
		return result, err
	}
	result.Add(p.JSRuntimeFile(), changed)
	return result, nil
}

func ensurePackageJSON(path string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	obj := map[string]any{}
	if err == nil {
		if len(bytes.TrimSpace(data)) > 0 {
			if err := json.Unmarshal(data, &obj); err != nil {
				return false, fmt.Errorf("parse %s: %w", path, err)
			}
		}
	}
	if obj["type"] == "module" && obj["private"] == true {
		return false, nil
	}
	obj["type"] = "module"
	obj["private"] = true
	out, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return false, err
	}
	out = append(out, '\n')
	changed, err := fsutil.WriteIfChanged(path, out, 0o644)
	if err != nil {
		return false, err
	}
	return changed, nil
}

func (a *Adapter) Scaffold(ctx context.Context, root string, year, day int, command string) (lang.ScaffoldResult, error) {
	result, err := a.Init(ctx, root, command)
	if err != nil {
		return result, err
	}
	p := paths.New(root)
	created, err := fsutil.WriteIfMissing(p.JSDayFile(year, day), []byte(daySource), 0o644)
	if err != nil {
		return result, err
	}
	result.Add(p.JSDayFile(year, day), created)
	return result, nil
}

func (a *Adapter) Prepare(ctx context.Context, root string, year, day int, command string) (lang.Prepared, error) {
	jsCmd := lang.CommandOrDefault(command, "node")
	if _, err := exec.LookPath(jsCmd); err != nil {
		return nil, &lang.MissingToolchainError{Tool: jsCmd, Hint: "install Node.js from https://nodejs.org/, Bun from https://bun.sh/, or Deno from https://deno.com/"}
	}
	p := paths.New(root)
	if _, err := os.Stat(p.JSDayFile(year, day)); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("no JavaScript solution for %d day %02d; run `advent new --lang js --year %d --day %d`", year, day, year, day)
		}
		return nil, err
	}
	if _, err := a.Init(ctx, root, jsCmd); err != nil {
		return nil, err
	}
	return &prepared{
		root:    p.Root,
		command: jsCmd,
		runtime: p.JSRuntimeFile(),
		dayFile: p.JSDayFile(year, day),
	}, nil
}

type prepared struct {
	root    string
	command string
	runtime string
	dayFile string
}

// invocation maps the configured runtime to its CLI. Bun and Deno need
// different arguments than node; anything else is passed the script directly.
func invocation(command, runtime, dayFile string, part int) (string, []string) {
	base := strings.ToLower(strings.TrimSuffix(filepath.Base(command), ".exe"))
	switch base {
	case "deno":
		return command, []string{"run", "--allow-read", "--allow-env", runtime, dayFile, strconv.Itoa(part)}
	case "bun":
		return command, []string{"run", runtime, dayFile, strconv.Itoa(part)}
	default:
		return command, []string{runtime, dayFile, strconv.Itoa(part)}
	}
}

func (p *prepared) RunPart(ctx context.Context, part int, input []byte) (lang.RunResult, error) {
	name, args := invocation(p.command, p.runtime, p.dayFile, part)
	cmd := exec.CommandContext(ctx, name, args...)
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
		p.JSSrcDir(year),
		p.JSRuntimeFile(),
		p.JSPackageFile(),
		filepath.Join(p.JS, "package-lock.json"),
	}
}
