// Package watch runs a debounced, serialized rebuild loop driven by filesystem
// events. It has no knowledge of how a rebuild is performed; callers inject it.
package watch

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/adapters"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/scanner"
)

// DefaultDebounce is the quiet period after the last relevant event before a rebuild.
const DefaultDebounce = 300 * time.Millisecond

// Config controls a single watch run.
type Config struct {
	// Root is the directory watched recursively. Event paths are reported under it.
	Root string
	// Ignore holds directory or file names skipped at any depth below Root.
	Ignore map[string]bool
	// Extensions holds lowercase extensions (with leading dot) whose changes trigger a rebuild.
	Extensions map[string]bool
	// Rebuild performs one graph rebuild. It is never called concurrently.
	// The context is canceled when Run is shutting down.
	Rebuild func(ctx context.Context) error
	// Report, if set, receives the result of every rebuild (nil on success).
	Report func(err error)
	// Debounce overrides DefaultDebounce when positive.
	Debounce time.Duration
	// Ready, if set, is called once the initial directories are registered
	// and events will be observed.
	Ready func()
}

// SupportedExtensions returns the extensions of languages that have an adapter
// in adapters.Registry, i.e. the files that are actually parsed.
func SupportedExtensions() map[string]bool {
	out := map[string]bool{}
	for ext, lang := range scanner.Extensions() {
		if _, ok := adapters.Registry[lang]; ok {
			out[ext] = true
		}
	}
	return out
}

// ExtensionsFor returns the extensions whose changes should trigger a rebuild
// when the config lists languages. It applies the same language filter as
// scanner.Scan: an empty list means every supported extension.
func ExtensionsFor(languages []string) map[string]bool {
	out := SupportedExtensions()
	if len(languages) == 0 {
		return out
	}
	allowed := map[string]bool{}
	for _, lang := range languages {
		allowed[lang] = true
	}
	for ext, lang := range scanner.Extensions() {
		if !allowed[lang] {
			delete(out, ext)
		}
	}
	return out
}

// IsIgnored reports whether any path segment of path, relative to root, is in ignore.
func IsIgnored(root, path string, ignore map[string]bool) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		rel = path
	}
	for _, seg := range strings.Split(filepath.ToSlash(rel), "/") {
		if seg != "" && seg != "." && ignore[seg] {
			return true
		}
	}
	return false
}

// WatchDirs returns root and every subdirectory below it that is not ignored.
// Ignored directories are skipped entirely, so their subtrees are never returned.
func WatchDirs(root string, ignore map[string]bool) ([]string, error) {
	var dirs []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || !info.IsDir() {
			return nil
		}
		if path != root && ignore[info.Name()] {
			return filepath.SkipDir
		}
		dirs = append(dirs, path)
		return nil
	})
	return dirs, err
}

// Run watches cfg.Root until ctx is canceled. Relevant events are coalesced by
// the debounce window into a single rebuild request. Rebuilds run on one
// goroutine, so at most one runs at a time; requests that arrive while a
// rebuild is running collapse into exactly one follow-up rebuild.
func Run(ctx context.Context, cfg Config) error {
	if cfg.Rebuild == nil {
		return errors.New("watch: Rebuild is required")
	}
	debounce := cfg.Debounce
	if debounce <= 0 {
		debounce = DefaultDebounce
	}

	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer w.Close()

	dirs, err := WatchDirs(cfg.Root, cfg.Ignore)
	if err != nil {
		return err
	}
	for _, d := range dirs {
		// A directory may vanish between the walk and Add; skip it rather than fail.
		_ = w.Add(d)
	}
	if cfg.Ready != nil {
		cfg.Ready()
	}

	trigger := make(chan struct{}, 1)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		buildLoop(ctx, trigger, cfg)
	}()
	// Wait for the build goroutine (and any in-flight rebuild) before returning.
	defer wg.Wait()

	var timer *time.Timer
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return nil
		case _, ok := <-w.Errors:
			if !ok {
				return nil
			}
		case ev, ok := <-w.Events:
			if !ok {
				return nil
			}
			if !relevant(w, cfg, ev) {
				continue
			}
			if timer != nil {
				timer.Stop()
			}
			timer = time.AfterFunc(debounce, func() {
				select {
				case trigger <- struct{}{}:
				default: // a request is already pending; it covers this change too
				}
			})
		}
	}
}

// relevant registers new directories with the watcher and reports whether an
// event should schedule a rebuild.
func relevant(w *fsnotify.Watcher, cfg Config, ev fsnotify.Event) bool {
	if IsIgnored(cfg.Root, ev.Name, cfg.Ignore) {
		return false
	}

	if ev.Has(fsnotify.Create) {
		if fi, err := os.Stat(ev.Name); err == nil && fi.IsDir() {
			dirs, _ := WatchDirs(ev.Name, cfg.Ignore)
			for _, d := range dirs {
				_ = w.Add(d)
			}
			// Files may already be inside the new directory and produce no events of their own.
			return true
		}
	}

	if !ev.Has(fsnotify.Write) && !ev.Has(fsnotify.Create) &&
		!ev.Has(fsnotify.Remove) && !ev.Has(fsnotify.Rename) {
		return false
	}
	ext := strings.ToLower(filepath.Ext(ev.Name))
	if cfg.Extensions[ext] {
		return true
	}
	// A removed or renamed path without an extension may have been a directory
	// holding sources, whose individual removals produce no events.
	return ext == "" && (ev.Has(fsnotify.Remove) || ev.Has(fsnotify.Rename))
}

func buildLoop(ctx context.Context, trigger <-chan struct{}, cfg Config) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-trigger:
		}
		err := cfg.Rebuild(ctx)
		if ctx.Err() != nil {
			return
		}
		if cfg.Report != nil {
			cfg.Report(err)
		}
	}
}
