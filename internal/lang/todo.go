package lang

import (
	"regexp"
	"strings"
)

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

// todoMarkers are the diagnostics that scaffolded placeholders produce in each
// language. Adapters that add a new placeholder should extend this list so the
// runner can report a pending "todo" part instead of a failure.
var todoMarkers = []string{
	"part 1 not implemented",
	"part 2 not implemented",
	"notimplementederror",
	"notimplementedexception",
	"runtime error: todo",
	"`todo` expression evaluated",
}

// StripANSI removes terminal escape sequences from a message.
func StripANSI(message string) string {
	return ansiPattern.ReplaceAllString(message, "")
}

// IsTodoOutput reports whether text is the output of a scaffolded placeholder
// that has not been implemented yet.
func IsTodoOutput(text string) bool {
	lower := strings.ToLower(StripANSI(text))
	for _, marker := range todoMarkers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}
