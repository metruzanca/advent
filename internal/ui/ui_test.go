package ui

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseMode(t *testing.T) {
	for _, tt := range []struct {
		in   string
		want Mode
	}{
		{"", Auto},
		{"auto", Auto},
		{"always", Always},
		{"never", Never},
		{" ALWAYS ", Always},
	} {
		got, err := ParseMode(tt.in)
		if err != nil {
			t.Fatalf("ParseMode(%q): %v", tt.in, err)
		}
		if got != tt.want {
			t.Fatalf("ParseMode(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
	if _, err := ParseMode("sometimes"); err == nil {
		t.Fatal("expected invalid mode to fail")
	}
}

func TestNeverIsPlain(t *testing.T) {
	var out, errOut bytes.Buffer
	u := New(&out, &errOut, Never)
	if got := u.StyleOut(Header, "hello"); got != "hello" {
		t.Fatalf("got %q", got)
	}
	if got := u.StyleErr(Error, "bad"); got != "bad" {
		t.Fatalf("got %q", got)
	}
}

func TestAutoWithBufferIsPlain(t *testing.T) {
	var out, errOut bytes.Buffer
	t.Setenv("NO_COLOR", "")
	t.Setenv("CLICOLOR_FORCE", "")
	u := New(&out, &errOut, Auto)
	if got := u.StyleOut(Header, "hello"); got != "hello" {
		t.Fatalf("got %q", got)
	}
}

func TestAlwaysEmitsANSI(t *testing.T) {
	var out, errOut bytes.Buffer
	u := New(&out, &errOut, Always)
	if got := u.StyleOut(Header, "hello"); !strings.Contains(got, "\x1b[") {
		t.Fatalf("expected ANSI, got %q", got)
	}
	if got := u.StyleErr(Error, "bad"); !strings.Contains(got, "\x1b[") {
		t.Fatalf("expected ANSI, got %q", got)
	}
}

func TestNilUIIsPlain(t *testing.T) {
	var u *UI
	if got := u.StyleOut(Header, "hello"); got != "hello" {
		t.Fatalf("got %q", got)
	}
}

func TestNoColorDisablesAuto(t *testing.T) {
	var out, errOut bytes.Buffer
	t.Setenv("NO_COLOR", "1")
	t.Setenv("CLICOLOR_FORCE", "1")
	u := New(&out, &errOut, Auto)
	if got := u.StyleOut(Header, "hello"); got != "hello" {
		t.Fatalf("got %q", got)
	}
}

func TestAlwaysOverridesNoColor(t *testing.T) {
	var out, errOut bytes.Buffer
	t.Setenv("NO_COLOR", "1")
	u := New(&out, &errOut, Always)
	if got := u.StyleOut(Header, "hello"); !strings.Contains(got, "\x1b[") {
		t.Fatalf("expected ANSI, got %q", got)
	}
}

func TestColorForceEnablesAutoOnBuffer(t *testing.T) {
	var out, errOut bytes.Buffer
	t.Setenv("NO_COLOR", "")
	t.Setenv("CLICOLOR_FORCE", "1")
	u := New(&out, &errOut, Auto)
	if got := u.StyleOut(Header, "hello"); !strings.Contains(got, "\x1b[") {
		t.Fatalf("expected ANSI, got %q", got)
	}
}
