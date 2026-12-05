package paths

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Paths struct {
	Root   string
	Go     string
	Gleam  string
	JS     string
	Cs     string
	Python string
	Scala  string
}

func New(root string) Paths {
	return Paths{
		Root:   root,
		Go:     filepath.Join(root, "go"),
		Gleam:  filepath.Join(root, "gleam"),
		JS:     filepath.Join(root, "js"),
		Cs:     filepath.Join(root, "cs"),
		Python: filepath.Join(root, "python"),
		Scala:  filepath.Join(root, "scala"),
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

// ExamplesFile holds the example inputs and answers for a day, split into
// part 1 and part 2 tables.
func (p Paths) ExamplesFile(year, day int) string {
	return filepath.Join(p.YearInputsDir(year), fmt.Sprintf("%02d.examples.toml", day))
}

// SupportDir is the hidden directory that holds all generated runner code.
func (p Paths) SupportDir() string {
	return filepath.Join(p.Root, ".advent")
}

func (p Paths) SupportGitignore() string {
	return filepath.Join(p.SupportDir(), ".gitignore")
}

func (p Paths) IsSupport(path string) bool {
	rel, err := filepath.Rel(p.SupportDir(), path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}

func (p Paths) GoDayDir(year, day int) string {
	return filepath.Join(p.Go, fmt.Sprintf("aoc%d", year), fmt.Sprintf("day%02d", day))
}

func (p Paths) GoSolutionFile(year, day int) string {
	return filepath.Join(p.GoDayDir(year, day), "solution.go")
}

func (p Paths) GoPackageName(day int) string {
	return fmt.Sprintf("day%02d", day)
}

func (p Paths) GoModFile() string {
	return filepath.Join(p.Go, "go.mod")
}

func (p Paths) GoSupportDir() string {
	return filepath.Join(p.SupportDir(), "go")
}

func (p Paths) GoSupportModFile() string {
	return filepath.Join(p.GoSupportDir(), "go.mod")
}

func (p Paths) GoSupportSumFile() string {
	return filepath.Join(p.GoSupportDir(), "go.sum")
}

func (p Paths) GoRuntimeDir() string {
	return filepath.Join(p.GoSupportDir(), "aocrun")
}

func (p Paths) GoRuntimeFile() string {
	return filepath.Join(p.GoRuntimeDir(), "aocrun.go")
}

func (p Paths) GoMainDir(year, day int) string {
	return filepath.Join(p.GoSupportDir(), "cmd", fmt.Sprintf("%d_%02d", year, day))
}

func (p Paths) GoMainFile(year, day int) string {
	return filepath.Join(p.GoMainDir(year, day), "main.go")
}

func (p Paths) GoMainPackage(year, day int) string {
	return fmt.Sprintf("./cmd/%d_%02d", year, day)
}

func (p Paths) GleamDayFile(year, day int) string {
	return filepath.Join(p.Gleam, "src", fmt.Sprintf("aoc_%d", year), fmt.Sprintf("day_%02d.gleam", day))
}

func (p Paths) GleamDayModule(year, day int) string {
	return fmt.Sprintf("aoc_%d/day_%02d", year, day)
}

func (p Paths) GleamRunnerModule(year, day int) string {
	return fmt.Sprintf("advent_runner_%d_%02d", year, day)
}

func (p Paths) GleamToml() string {
	return filepath.Join(p.Gleam, "gleam.toml")
}

func (p Paths) GleamManifest() string {
	return filepath.Join(p.Gleam, "manifest.toml")
}

func (p Paths) GleamSrcDir() string {
	return filepath.Join(p.Gleam, "src")
}

func (p Paths) GleamSupportDir() string {
	return filepath.Join(p.SupportDir(), "gleam")
}

func (p Paths) GleamSupportToml() string {
	return filepath.Join(p.GleamSupportDir(), "gleam.toml")
}

func (p Paths) GleamSupportManifest() string {
	return filepath.Join(p.GleamSupportDir(), "manifest.toml")
}

func (p Paths) GleamSupportSrcDir() string {
	return filepath.Join(p.GleamSupportDir(), "src")
}

func (p Paths) GleamRuntimeFile() string {
	return filepath.Join(p.GleamSupportSrcDir(), "advent_runtime.gleam")
}

func (p Paths) GleamRuntimeFFI() string {
	return filepath.Join(p.GleamSupportSrcDir(), "advent_runtime_ffi.erl")
}

func (p Paths) GleamRunnerFile(year, day int) string {
	return filepath.Join(p.GleamSupportSrcDir(), fmt.Sprintf("advent_runner_%d_%02d.gleam", year, day))
}

func (p Paths) GleamSupportHash() string {
	return filepath.Join(p.GleamSupportDir(), ".user-deps-hash")
}

func (p Paths) JSDayFile(year, day int) string {
	return filepath.Join(p.JS, fmt.Sprintf("aoc%d", year), fmt.Sprintf("day%02d.js", day))
}

func (p Paths) JSSrcDir(year int) string {
	return filepath.Join(p.JS, fmt.Sprintf("aoc%d", year))
}

func (p Paths) JSPackageFile() string {
	return filepath.Join(p.JS, "package.json")
}

func (p Paths) JSSupportDir() string {
	return filepath.Join(p.SupportDir(), "js")
}

func (p Paths) JSRuntimeFile() string {
	return filepath.Join(p.JSSupportDir(), "advent_runtime.mjs")
}

func (p Paths) CsYearDir(year int) string {
	return filepath.Join(p.Cs, fmt.Sprintf("Aoc%d", year))
}

func (p Paths) CsDayFile(year, day int) string {
	return filepath.Join(p.CsYearDir(year), fmt.Sprintf("Day%02d.cs", day))
}

func (p Paths) CsNamespace(year int) string {
	return fmt.Sprintf("Aoc%d", year)
}

func (p Paths) CsDayClass(year, day int) string {
	return fmt.Sprintf("%s.Day%02d", p.CsNamespace(year), day)
}

// CsProjectFile is the project advent creates when the user has no C# project
// yet. If the user already has a project in cs/, that one is used instead.
func (p Paths) CsProjectFile() string {
	return filepath.Join(p.Cs, "Advent.csproj")
}

func (p Paths) CsSupportDir() string {
	return filepath.Join(p.SupportDir(), "cs")
}

func (p Paths) CsRunnerDir() string {
	return filepath.Join(p.CsSupportDir(), "runner")
}

func (p Paths) CsRunnerProjectFile() string {
	return filepath.Join(p.CsRunnerDir(), "runner.csproj")
}

func (p Paths) CsRunnerProgramFile() string {
	return filepath.Join(p.CsRunnerDir(), "Program.cs")
}

func (p Paths) CsRunnerRuntimeFile() string {
	return filepath.Join(p.CsRunnerDir(), "Runtime.cs")
}

func (p Paths) CsRunnerDll(tfm string) string {
	return filepath.Join(p.CsRunnerDir(), "bin", "Debug", tfm, "advent_runner.dll")
}

func (p Paths) PyYearDir(year int) string {
	return filepath.Join(p.Python, fmt.Sprintf("aoc%d", year))
}

func (p Paths) PyPackageInitFile(year int) string {
	return filepath.Join(p.PyYearDir(year), "__init__.py")
}

func (p Paths) PyDayFile(year, day int) string {
	return filepath.Join(p.PyYearDir(year), fmt.Sprintf("day%02d.py", day))
}

func (p Paths) PyModuleName(year, day int) string {
	return fmt.Sprintf("aoc%d.day%02d", year, day)
}

func (p Paths) PySupportDir() string {
	return filepath.Join(p.SupportDir(), "python")
}

func (p Paths) PyRunnerFile() string {
	return filepath.Join(p.PySupportDir(), "runner.py")
}

func (p Paths) ScalaProjectFile() string {
	return filepath.Join(p.Scala, "project.scala")
}

func (p Paths) ScalaSrcDir() string {
	return filepath.Join(p.Scala, "src")
}

func (p Paths) ScalaYearSrcDir(year int) string {
	return filepath.Join(p.ScalaSrcDir(), fmt.Sprintf("aoc%d", year))
}

func (p Paths) ScalaDayFile(year, day int) string {
	return filepath.Join(p.ScalaYearSrcDir(year), fmt.Sprintf("Day%02d.scala", day))
}

func (p Paths) ScalaDayClass(year, day int) string {
	return fmt.Sprintf("aoc%d.Day%02d", year, day)
}

func (p Paths) ScalaSupportDir() string {
	return filepath.Join(p.SupportDir(), "scala")
}

func (p Paths) ScalaRuntimeFile() string {
	return filepath.Join(p.ScalaSupportDir(), "advent_runtime.scala")
}

func (p Paths) LanguageRoot(name string) string {
	switch name {
	case "go":
		return p.Go
	case "gleam":
		return p.Gleam
	case "js":
		return p.JS
	case "cs":
		return p.Cs
	case "python":
		return p.Python
	case "scala":
		return p.Scala
	default:
		return ""
	}
}
