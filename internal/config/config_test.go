package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAddLanguageIsIdempotent(t *testing.T) {
	cfg := New()
	if !cfg.AddLanguage("go") {
		t.Fatal("expected go to be added")
	}
	if cfg.AddLanguage("golang") {
		t.Fatal("expected golang to normalize and be skipped")
	}
	if !cfg.AddLanguage("javascript") {
		t.Fatal("expected javascript to be added as js")
	}
	if len(cfg.Languages) != 2 || cfg.Languages[0] != "go" || cfg.Languages[1] != "js" {
		t.Fatalf("unexpected languages: %v", cfg.Languages)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	root := t.TempDir()
	cfg := New()
	cfg.AddLanguage("go")
	cfg.AddLanguage("gleam")
	if err := Save(root, cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Languages) != 2 || loaded.Version != 1 {
		t.Fatalf("unexpected config: %+v", loaded)
	}
}

func TestFindRootWalksUp(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, FileName), []byte("version = 1\nlanguages = [\"go\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	found, ok := FindRoot(nested)
	if !ok {
		t.Fatal("expected to find the root")
	}
	if found != root {
		t.Fatalf("got %s, want %s", found, root)
	}
}

func TestResolveLanguages(t *testing.T) {
	cfg := New()
	cfg.AddLanguage("go")
	cfg.AddLanguage("js")

	all, err := ResolveLanguages(cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("got %v", all)
	}

	one, err := ResolveLanguages(cfg, []string{"js"})
	if err != nil {
		t.Fatal(err)
	}
	if len(one) != 1 || one[0] != "js" {
		t.Fatalf("got %v", one)
	}

	if _, err := ResolveLanguages(cfg, []string{"gleam"}); err == nil {
		t.Fatal("expected uninitialized language to fail")
	}
	if _, err := ResolveLanguages(cfg, []string{"cobol"}); err == nil {
		t.Fatal("expected unknown language to fail")
	}

	cfg.Languages = append(cfg.Languages, "cobol")
	if _, err := ResolveLanguages(cfg, nil); err == nil {
		t.Fatal("expected an invalid configured language to fail")
	}
}
