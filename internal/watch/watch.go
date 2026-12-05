package watch

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

type Target struct {
	Path string
	Lang string // empty means "all selected languages"
}

// Watch watches the targets until the context is cancelled. Changes are
// debounced, then passed to onChange. An empty language list means all selected
// languages.
func Watch(ctx context.Context, targets []Target, debounce time.Duration, onChange func(langs []string) error) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()

	dirs := map[string]string{}
	exact := map[string]string{}
	for _, target := range targets {
		info, err := os.Stat(target.Path)
		if err != nil {
			continue
		}
		abs, err := filepath.Abs(target.Path)
		if err != nil {
			continue
		}
		if info.IsDir() {
			dirs[abs] = target.Lang
			if err := addRecursive(watcher, abs); err != nil {
				return err
			}
			continue
		}
		parent := filepath.Dir(abs)
		exact[abs] = target.Lang
		if _, ok := dirs[parent]; !ok {
			dirs[parent] = target.Lang
			if err := addRecursive(watcher, parent); err != nil {
				return err
			}
		}
	}

	if debounce <= 0 {
		debounce = 250 * time.Millisecond
	}
	var timer *time.Timer
	var timerC <-chan time.Time
	pending := map[string]bool{}
	all := false

	for {
		select {
		case <-ctx.Done():
			return nil
		case err, ok := <-watcher.Errors:
			if !ok {
				return nil
			}
			return fmt.Errorf("watch error: %w", err)
		case event, ok := <-watcher.Events:
			if !ok {
				return nil
			}
			if event.Op == fsnotify.Chmod {
				continue
			}
			path, err := filepath.Abs(event.Name)
			if err != nil {
				continue
			}
			if isGenerated(path) {
				continue
			}
			if event.Op&fsnotify.Create != 0 {
				if info, err := os.Stat(path); err == nil && info.IsDir() {
					_ = addRecursive(watcher, path)
				}
			}
			lang, matched := match(path, exact, dirs)
			if !matched {
				continue
			}
			if lang == "" {
				all = true
			} else {
				pending[lang] = true
			}
			if timer != nil {
				timer.Stop()
			}
			timer = time.NewTimer(debounce)
			timerC = timer.C
		case <-timerC:
			timerC = nil
			langs := make([]string, 0, len(pending))
			for lang := range pending {
				langs = append(langs, lang)
			}
			sort.Strings(langs)
			runAll := all
			pending = map[string]bool{}
			all = false
			if runAll {
				langs = nil
			}
			if len(langs) == 0 && !runAll {
				continue
			}
			if err := onChange(langs); err != nil {
				// The callback is responsible for printing run errors. If it
				// returns something fatal, stop watching.
				if ctx.Err() != nil {
					return nil
				}
				return err
			}
		}
	}
}

func isGenerated(path string) bool {
	base := filepath.Base(path)
	return base == "main.go" || strings.HasPrefix(base, "advent_runner_")
}

func addRecursive(watcher *fsnotify.Watcher, root string) error {
	return filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !entry.IsDir() {
			return nil
		}
		switch entry.Name() {
		case ".bloop", ".bsp", ".git", ".metals", ".scala-build", ".venv", "__pycache__", "bin", "build", "node_modules", "obj", "target", "venv":
			if path != root {
				return filepath.SkipDir
			}
		}
		return watcher.Add(path)
	})
}

func match(path string, exact map[string]string, dirs map[string]string) (string, bool) {
	if lang, ok := exact[path]; ok {
		return lang, true
	}
	bestLen := -1
	bestLang := ""
	for root, lang := range dirs {
		if path == root || strings.HasPrefix(path, root+string(os.PathSeparator)) {
			if len(root) > bestLen {
				bestLen = len(root)
				bestLang = lang
			}
		}
	}
	if bestLen >= 0 {
		return bestLang, true
	}
	return "", false
}
