package ui

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	xterm "github.com/charmbracelet/x/term"
	"github.com/muesli/termenv"
)

type Mode string

const (
	Auto   Mode = "auto"
	Always Mode = "always"
	Never  Mode = "never"
)

func ParseMode(raw string) (Mode, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", string(Auto):
		return Auto, nil
	case string(Always):
		return Always, nil
	case string(Never):
		return Never, nil
	default:
		return Auto, fmt.Errorf("invalid color mode %q (expected auto, always, or never)", raw)
	}
}

type Style int

const (
	Plain Style = iota
	Header
	Language
	Success
	Warning
	Error
	Dim
	Bold
)

type UI struct {
	Out io.Writer
	Err io.Writer
	out painter
	err painter
}

func New(out, errOut io.Writer, mode Mode) *UI {
	return &UI{
		Out: out,
		Err: errOut,
		out: newPainter(out, mode),
		err: newPainter(errOut, mode),
	}
}

func (u *UI) StyleOut(style Style, text string) string {
	if u == nil {
		return text
	}
	return u.out.render(style, text)
}

func (u *UI) StyleErr(style Style, text string) string {
	if u == nil {
		return text
	}
	return u.err.render(style, text)
}

type painter struct {
	enabled bool
	styles  map[Style]lipgloss.Style
}

func newPainter(w io.Writer, mode Mode) painter {
	if mode == Never {
		return painter{}
	}
	force := envForced()
	enabled := mode == Always
	if mode == Auto {
		enabled = !envDisabled() && (force || IsTerminal(w))
	}
	if !enabled || w == nil {
		return painter{}
	}

	renderer := lipgloss.NewRenderer(w)
	if mode == Always || force {
		renderer.SetColorProfile(termenv.TrueColor)
	}
	return painter{enabled: true, styles: newStyles(renderer)}
}

func newStyles(r *lipgloss.Renderer) map[Style]lipgloss.Style {
	return map[Style]lipgloss.Style{
		Plain: r.NewStyle(),
		Header: r.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{
			Light: "#6D28D9",
			Dark:  "#C4B5FD",
		}),
		Language: r.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{
			Light: "#0E7490",
			Dark:  "#67E8F9",
		}),
		Success: r.NewStyle().Foreground(lipgloss.AdaptiveColor{
			Light: "#15803D",
			Dark:  "#86EFAC",
		}),
		Warning: r.NewStyle().Foreground(lipgloss.AdaptiveColor{
			Light: "#A16207",
			Dark:  "#FDE047",
		}),
		Error: r.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{
			Light: "#B91C1C",
			Dark:  "#FCA5A5",
		}),
		Dim:  r.NewStyle().Faint(true),
		Bold: r.NewStyle().Bold(true),
	}
}

func (p painter) render(style Style, text string) string {
	if !p.enabled || text == "" || style == Plain {
		return text
	}
	s, ok := p.styles[style]
	if !ok {
		return text
	}
	return s.Render(text)
}

func envDisabled() bool {
	return os.Getenv("NO_COLOR") != ""
}

func envForced() bool {
	value := os.Getenv("CLICOLOR_FORCE")
	return value != "" && value != "0"
}

// IsTerminal reports whether w is an interactive terminal.
func IsTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	return xterm.IsTerminal(f.Fd())
}

// IsTerminalReader reports whether r is an interactive terminal.
func IsTerminalReader(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	return xterm.IsTerminal(f.Fd())
}

// Width returns the terminal width of w in columns, or zero when w is not a
// terminal or the size cannot be read (for example when piped to a file).
func Width(w io.Writer) int {
	f, ok := w.(*os.File)
	if !ok {
		return 0
	}
	width, _, err := xterm.GetSize(f.Fd())
	if err != nil {
		return 0
	}
	return width
}
