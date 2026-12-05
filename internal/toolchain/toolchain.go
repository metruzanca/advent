package toolchain

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/huh"

	"github.com/metruzanca/advent/internal/lang"
)

// Candidate is an executable found on PATH together with its version output.
type Candidate struct {
	Name    string
	Version string
}

// Label renders the candidate for prompts and status lines.
func (c Candidate) Label() string {
	if c.Version == "" {
		return c.Name
	}
	return c.Name + " (" + c.Version + ")"
}

const versionTimeout = 10 * time.Second

// Discover looks up each candidate on PATH, skipping names that are missing,
// point at an already-seen executable, or are older than the tool's minimum
// version.
func Discover(ctx context.Context, tool lang.Tool) []Candidate {
	seen := make(map[string]bool)
	var out []Candidate
	for _, name := range tool.Candidates {
		path, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		if resolved, err := filepath.EvalSymlinks(path); err == nil {
			path = resolved
		}
		if seen[path] {
			continue
		}
		seen[path] = true
		version := readVersion(ctx, name, tool.VersionArgs)
		if !compatible(version, tool.MinimumVersion) {
			continue
		}
		out = append(out, Candidate{Name: name, Version: version})
	}
	return out
}

func readVersion(ctx context.Context, name string, args []string) string {
	if len(args) == 0 {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, versionTimeout)
	defer cancel()
	out, _ := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if len(out) == 0 {
		return ""
	}
	return firstLine(string(out))
}

func firstLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if i := strings.Index(line, " ("); i > 0 {
			line = line[:i]
		}
		return line
	}
	return ""
}

var versionPattern = regexp.MustCompile(`(\d+)\.(\d+)`)

func parseVersion(text string) (int, int, bool) {
	match := versionPattern.FindStringSubmatch(text)
	if match == nil {
		return 0, 0, false
	}
	major, err := strconv.Atoi(match[1])
	if err != nil {
		return 0, 0, false
	}
	minor, err := strconv.Atoi(match[2])
	if err != nil {
		return 0, 0, false
	}
	return major, minor, true
}

func compatible(version, minimum string) bool {
	if minimum == "" || version == "" {
		return true
	}
	minMajor, minMinor, ok := parseVersion(minimum)
	if !ok {
		return true
	}
	major, minor, ok := parseVersion(version)
	if !ok {
		return true
	}
	if major != minMajor {
		return major > minMajor
	}
	return minor >= minMinor
}

// Choose returns the executable to use. It only prompts when several
// candidates are available and the caller has a terminal.
func Choose(ctx context.Context, language string, tool lang.Tool, candidates []Candidate, current string, in io.Reader, out io.Writer, interactive bool) (Candidate, error) {
	current = strings.TrimSpace(current)
	if len(candidates) == 0 {
		return Candidate{Name: lang.CommandOrDefault(current, tool.Default)}, nil
	}
	choice := preferred(candidates, tool, current)
	if !interactive || len(candidates) == 1 {
		return choice, nil
	}

	options := make([]huh.Option[string], 0, len(candidates))
	for _, candidate := range candidates {
		options = append(options, huh.NewOption(candidate.Label(), candidate.Name))
	}
	selected := choice.Name
	form := huh.NewForm(huh.NewGroup(
		huh.NewSelect[string]().
			Title("Which " + title(language) + " executable?").
			Description("Detected on PATH. Saved to advent.toml as [" + language + "] cmd.").
			Options(options...).
			Value(&selected),
	)).
		WithInput(in).
		WithOutput(out).
		WithTheme(huh.ThemeCharm()).
		WithAccessible(os.Getenv("ACCESSIBLE") != "")
	if err := form.RunWithContext(ctx); err != nil {
		return Candidate{}, err
	}
	for _, candidate := range candidates {
		if candidate.Name == selected {
			return candidate, nil
		}
	}
	return choice, nil
}

func preferred(candidates []Candidate, tool lang.Tool, current string) Candidate {
	for _, candidate := range candidates {
		if candidate.Name == current {
			return candidate
		}
	}
	for _, candidate := range candidates {
		if candidate.Name == tool.Default {
			return candidate
		}
	}
	return candidates[0]
}

func title(language string) string {
	switch language {
	case "js":
		return "JavaScript"
	case "cs":
		return "C#"
	case "python":
		return "Python"
	case "go":
		return "Go"
	case "gleam":
		return "Gleam"
	case "scala":
		return "Scala"
	default:
		return language
	}
}
