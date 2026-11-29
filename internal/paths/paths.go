package paths

import (
	"fmt"
	"path/filepath"
)

type Paths struct {
	Root  string
	Go    string
	Gleam string
	JS    string
}

func New(root string) Paths {
	return Paths{
		Root:  root,
		Go:    filepath.Join(root, "go"),
		Gleam: filepath.Join(root, "gleam"),
		JS:    filepath.Join(root, "js"),
	}
}

func (p Paths) InputsDir() string {
	return filepath.Join(p.Root, "inputs")
}

func (p Paths) YearInputsDir(year int) string {
	return filepath.Join(p.InputsDir(), fmt.Sprintf("%d", year))
}

func (p Paths) InputFile(year, day int) string {
	return filepath.Join(p.YearInputsDir(year), fmt.Sprintf("%02d.txt", day))
}

func (p Paths) ExampleFile(year, day int) string {
	return filepath.Join(p.YearInputsDir(year), fmt.Sprintf("%02d.example.txt", day))
}

func (p Paths) GoDayDir(year, day int) string {
	return filepath.Join(p.Go, fmt.Sprintf("aoc%d", year), fmt.Sprintf("day%02d", day))
}

func (p Paths) GoMainFile(year, day int) string {
	return filepath.Join(p.GoDayDir(year, day), "main.go")
}

func (p Paths) GoSolutionFile(year, day int) string {
	return filepath.Join(p.GoDayDir(year, day), "solution.go")
}

func (p Paths) GoRuntimeDir() string {
	return filepath.Join(p.Go, "internal", "aocrun")
}

func (p Paths) GoRuntimeFile() string {
	return filepath.Join(p.GoRuntimeDir(), "aocrun.go")
}

func (p Paths) GoModFile() string {
	return filepath.Join(p.Go, "go.mod")
}

func (p Paths) GleamDayFile(year, day int) string {
	return filepath.Join(p.Gleam, "src", fmt.Sprintf("aoc_%d", year), fmt.Sprintf("day_%02d.gleam", day))
}

func (p Paths) GleamDayModule(year, day int) string {
	return fmt.Sprintf("aoc_%d/day_%02d", year, day)
}

func (p Paths) GleamRunnerFile(year, day int) string {
	return filepath.Join(p.Gleam, "src", fmt.Sprintf("advent_runner_%d_%02d.gleam", year, day))
}

func (p Paths) GleamRunnerModule(year, day int) string {
	return fmt.Sprintf("advent_runner_%d_%02d", year, day)
}

func (p Paths) GleamRuntimeFile() string {
	return filepath.Join(p.Gleam, "src", "advent_runtime.gleam")
}

func (p Paths) GleamRuntimeFFI() string {
	return filepath.Join(p.Gleam, "src", "advent_runtime_ffi.erl")
}

func (p Paths) GleamToml() string {
	return filepath.Join(p.Gleam, "gleam.toml")
}

func (p Paths) GleamSrcDir() string {
	return filepath.Join(p.Gleam, "src")
}

func (p Paths) JSDayFile(year, day int) string {
	return filepath.Join(p.JS, fmt.Sprintf("aoc%d", year), fmt.Sprintf("day%02d.js", day))
}

func (p Paths) JSDayRel(year, day int) string {
	return filepath.Join(fmt.Sprintf("aoc%d", year), fmt.Sprintf("day%02d.js", day))
}

func (p Paths) JSRuntimeFile() string {
	return filepath.Join(p.JS, "advent_runtime.mjs")
}

func (p Paths) JSPackageFile() string {
	return filepath.Join(p.JS, "package.json")
}

func (p Paths) JSSrcDir(year int) string {
	return filepath.Join(p.JS, fmt.Sprintf("aoc%d", year))
}

func (p Paths) LanguageRoot(name string) string {
	switch name {
	case "go":
		return p.Go
	case "gleam":
		return p.Gleam
	case "js":
		return p.JS
	default:
		return ""
	}
}
