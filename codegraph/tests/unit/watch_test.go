package unit

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/watch"
)

const (
	watchDebounce = 50 * time.Millisecond
	watchDeadline = 5 * time.Second
	// quiet is how long negative checks wait; several debounce windows.
	watchQuiet = 4 * watchDebounce
)

// rebuildRecorder is a fake rebuild that reports each call on a channel.
type rebuildRecorder struct {
	calls chan struct{}
	count atomic.Int32
	err   error
}

func newRecorder(err error) *rebuildRecorder {
	return &rebuildRecorder{calls: make(chan struct{}, 100), err: err}
}

func (r *rebuildRecorder) rebuild(ctx context.Context) error {
	r.count.Add(1)
	select {
	case r.calls <- struct{}{}:
	default:
	}
	return r.err
}

// startWatch runs watch.Run on root in the background and stops it at test end.
// It returns once the watcher has registered its directories, so changes made
// afterwards are observed.
func startWatch(t *testing.T, root string, ignore map[string]bool, rebuild func(context.Context) error, report func(error)) {
	t.Helper()
	startWatchExts(t, root, ignore, map[string]bool{".go": true}, rebuild, report)
}

// startWatchExts is startWatch with an explicit set of triggering extensions.
func startWatchExts(t *testing.T, root string, ignore, exts map[string]bool, rebuild func(context.Context) error, report func(error)) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- watch.Run(ctx, watch.Config{
			Root:       root,
			Ignore:     ignore,
			Extensions: exts,
			Rebuild:    rebuild,
			Report:     report,
			Debounce:   watchDebounce,
			Ready:      func() { close(ready) },
		})
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(watchDeadline):
			t.Error("watch.Run did not return after cancel")
		}
	})
	select {
	case <-ready:
	case err := <-done:
		t.Fatalf("watch.Run exited early: %v", err)
	case <-time.After(watchDeadline):
		t.Fatal("watcher did not become ready")
	}
}

func waitCall(t *testing.T, r *rebuildRecorder) {
	t.Helper()
	select {
	case <-r.calls:
	case <-time.After(watchDeadline):
		t.Fatal("timed out waiting for rebuild")
	}
}

func noCallWithin(t *testing.T, r *rebuildRecorder, d time.Duration) {
	t.Helper()
	select {
	case <-r.calls:
		t.Fatal("unexpected rebuild")
	case <-time.After(d):
	}
}

func writeWatchFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("package x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestWatch_IgnoredSubtreeNotWatched(t *testing.T) {
	root := t.TempDir()
	writeWatchFile(t, filepath.Join(root, "node_modules", "pkg", "sub", "a.go"))
	writeWatchFile(t, filepath.Join(root, "src", "b.go"))

	dirs, err := watch.WatchDirs(root, map[string]bool{"node_modules": true})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, d := range dirs {
		seen[d] = true
	}
	if seen[filepath.Join(root, "node_modules")] || seen[filepath.Join(root, "node_modules", "pkg", "sub")] {
		t.Fatalf("ignored subtree was returned for watching: %v", dirs)
	}
	if !seen[filepath.Join(root, "src")] || !seen[root] {
		t.Fatalf("expected root and src to be watched, got %v", dirs)
	}
}

func TestWatch_IsIgnoredMatchesAnySegment(t *testing.T) {
	root := "/proj"
	ignore := map[string]bool{"node_modules": true}
	if !watch.IsIgnored(root, "/proj/web/node_modules/x/index.go", ignore) {
		t.Error("nested ignored segment was not matched")
	}
	if watch.IsIgnored(root, "/proj/web/src/index.go", ignore) {
		t.Error("non-ignored path was matched")
	}
}

func TestWatch_NewDirectoryPickedUp(t *testing.T) {
	root := t.TempDir()
	r := newRecorder(nil)
	startWatch(t, root, nil, r.rebuild, nil)

	// Creating the directory triggers a rebuild and must register it with the watcher.
	if err := os.Mkdir(filepath.Join(root, "newpkg"), 0o755); err != nil {
		t.Fatal(err)
	}
	waitCall(t, r)

	// A file created inside the new directory must now be observed.
	writeWatchFile(t, filepath.Join(root, "newpkg", "a.go"))
	waitCall(t, r)
}

func TestWatch_DeleteTriggersRebuild(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "gone.go")
	writeWatchFile(t, file)

	r := newRecorder(nil)
	startWatch(t, root, nil, r.rebuild, nil)

	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	waitCall(t, r)
}

func TestWatch_IgnoredPathEventsDoNotTrigger(t *testing.T) {
	root := t.TempDir()
	r := newRecorder(nil)
	startWatch(t, root, map[string]bool{"node_modules": true}, r.rebuild, nil)

	// Create an ignored directory after the watch started, then a source file inside it.
	if err := os.Mkdir(filepath.Join(root, "node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeWatchFile(t, filepath.Join(root, "node_modules", "x.go"))
	noCallWithin(t, r, watchQuiet)

	// Sanity check that the watcher is alive: a non-ignored change does trigger.
	writeWatchFile(t, filepath.Join(root, "ok.go"))
	waitCall(t, r)
}

func TestWatch_DebounceCoalescesBurst(t *testing.T) {
	root := t.TempDir()
	r := newRecorder(nil)
	startWatch(t, root, nil, r.rebuild, nil)

	for i := 0; i < 20; i++ {
		writeWatchFile(t, filepath.Join(root, "f"+string(rune('a'+i))+".go"))
	}
	waitCall(t, r)
	noCallWithin(t, r, watchQuiet)
	if n := r.count.Load(); n != 1 {
		t.Fatalf("burst produced %d rebuilds, want 1", n)
	}
}

func TestWatch_RebuildNeverConcurrent(t *testing.T) {
	root := t.TempDir()

	var active, maxActive atomic.Int32
	entered := make(chan struct{}, 10)
	release := make(chan struct{}, 10)
	var calls atomic.Int32

	rebuild := func(ctx context.Context) error {
		calls.Add(1)
		n := active.Add(1)
		for {
			m := maxActive.Load()
			if n <= m || maxActive.CompareAndSwap(m, n) {
				break
			}
		}
		entered <- struct{}{}
		<-release
		active.Add(-1)
		return nil
	}
	startWatch(t, root, nil, rebuild, nil)

	// First change starts a rebuild that blocks until released.
	writeWatchFile(t, filepath.Join(root, "a.go"))
	select {
	case <-entered:
	case <-time.After(watchDeadline):
		t.Fatal("first rebuild did not start")
	}

	// Changes during the build must not start a second one while it is blocked.
	writeWatchFile(t, filepath.Join(root, "b.go"))
	writeWatchFile(t, filepath.Join(root, "c.go"))
	select {
	case <-entered:
		t.Fatal("second rebuild started while first was still running")
	case <-time.After(watchQuiet):
	}

	// Releasing the first build yields exactly one follow-up build.
	release <- struct{}{}
	select {
	case <-entered:
	case <-time.After(watchDeadline):
		t.Fatal("follow-up rebuild did not start")
	}
	release <- struct{}{}
	time.Sleep(watchQuiet)

	if m := maxActive.Load(); m != 1 {
		t.Fatalf("max concurrent rebuilds = %d, want 1", m)
	}
	if c := calls.Load(); c != 2 {
		t.Fatalf("rebuild calls = %d, want 2", c)
	}
}

func TestWatch_BuildErrorReported(t *testing.T) {
	root := t.TempDir()
	r := newRecorder(errors.New("boom"))

	reported := make(chan error, 10)
	startWatch(t, root, nil, r.rebuild, func(err error) { reported <- err })

	writeWatchFile(t, filepath.Join(root, "a.go"))
	select {
	case err := <-reported:
		if err == nil || !strings.Contains(err.Error(), "boom") {
			t.Fatalf("reported error = %v, want boom", err)
		}
	case <-time.After(watchDeadline):
		t.Fatal("build error was not reported")
	}
}

func TestWatch_LanguagesFilterGatesRebuilds(t *testing.T) {
	t.Run("listed language triggers, other language does not", func(t *testing.T) {
		root := t.TempDir()
		r := newRecorder(nil)
		startWatchExts(t, root, nil, watch.ExtensionsFor([]string{"go"}), r.rebuild, nil)

		writeWatchFile(t, filepath.Join(root, "app.py"))
		noCallWithin(t, r, watchQuiet)

		writeWatchFile(t, filepath.Join(root, "main.go"))
		waitCall(t, r)
	})

	t.Run("empty languages triggers on every supported language", func(t *testing.T) {
		root := t.TempDir()
		r := newRecorder(nil)
		startWatchExts(t, root, nil, watch.ExtensionsFor(nil), r.rebuild, nil)

		writeWatchFile(t, filepath.Join(root, "app.py"))
		waitCall(t, r)

		writeWatchFile(t, filepath.Join(root, "main.go"))
		waitCall(t, r)
	})
}

func TestSupportedExtensions_FromRegistry(t *testing.T) {
	exts := watch.SupportedExtensions()
	for _, ext := range []string{".go", ".py", ".ts", ".java", ".rs"} {
		if !exts[ext] {
			t.Errorf("%s missing from supported extensions", ext)
		}
	}
	if !exts[".php"] {
		t.Error(".php missing from supported extensions")
	}
}
