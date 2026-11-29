package version

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

// These values are injected by goreleaser at build time.
var (
	Version = "dev"
	Commit  = ""
	Date    = ""
)

// String returns the version without a leading "v".
// For `go install module@version` builds it falls back to the module
// version recorded in the binary's build info.
func String() string {
	v := strings.TrimSpace(Version)
	if v == "" || v == "dev" {
		if info, ok := debug.ReadBuildInfo(); ok {
			if mv := strings.TrimSpace(info.Main.Version); mv != "" && mv != "(devel)" {
				v = mv
			}
		}
	}
	if v == "" || v == "dev" {
		return "dev"
	}
	return strings.TrimPrefix(v, "v")
}

// Display returns a version suitable for CLI output.
func Display() string {
	v := String()
	if v == "dev" {
		return v
	}
	return "v" + v
}

// Full returns the multi-line version command output.
func Full() string {
	var b strings.Builder
	fmt.Fprintf(&b, "advent %s\n", Display())
	if Commit != "" {
		fmt.Fprintf(&b, "commit: %s\n", Commit)
	}
	if Date != "" {
		fmt.Fprintf(&b, "built:  %s\n", Date)
	}
	fmt.Fprintf(&b, "go:     %s\n", runtime.Version())
	return b.String()
}
