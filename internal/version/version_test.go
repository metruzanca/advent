package version

import "testing"

func TestStringNormalizesVersion(t *testing.T) {
	old := Version
	defer func() { Version = old }()
	Version = "v1.2.3"
	if got := String(); got != "1.2.3" {
		t.Fatalf("got %q", got)
	}
	if got := Display(); got != "v1.2.3" {
		t.Fatalf("got %q", got)
	}
}

func TestDisplayDev(t *testing.T) {
	old := Version
	defer func() { Version = old }()
	Version = "dev"
	if got := Display(); got != "dev" && got != "v"+String() {
		t.Fatalf("got %q", got)
	}
}
