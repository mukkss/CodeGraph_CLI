package unit

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/adapters"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/config"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/models"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/scanner"
)

// chdirTemp creates a temp project dir, makes it the working directory
// (config is resolved relative to cwd), and restores the old cwd on cleanup.
func chdirTemp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })
	return dir
}

// writeFile creates rel under root with the given content, making parent dirs.
func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

// writeConfig writes .codegraph/config.yaml under the cwd.
func writeConfig(t *testing.T, yaml string) {
	t.Helper()
	writeFile(t, ".", filepath.Join(config.Dir, config.ConfigFile), yaml)
}

// scannedRel returns scanned files as "relpath => language", sorted.
func scannedRel(t *testing.T, root string, files []models.FileRecord) []string {
	t.Helper()
	var out []string
	for _, f := range files {
		rel, err := filepath.Rel(root, f.Path)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, filepath.ToSlash(rel)+" => "+f.Language)
	}
	sort.Strings(out)
	return out
}

func TestScanner_LanguageByExtension(t *testing.T) {
	root := chdirTemp(t)
	writeConfig(t, "ignore:\n  - node_modules\n")

	cases := map[string]string{
		"main.go":    "go",
		"app.py":     "python",
		"index.js":   "javascript",
		"view.jsx":   "javascript",
		"mod.mjs":    "javascript",
		"svc.ts":     "typescript",
		"comp.tsx":   "typescript",
		"Main.java":  "java",
		"lib.rs":     "rust",
		"util.c":     "c",
		"util.h":     "c",
		"engine.cpp": "cpp",
		"engine.cc":  "cpp",
		"engine.cxx": "cpp",
		"engine.hpp": "cpp",
		"Service.cs": "csharp",
		"tool.rb":    "ruby",
		"App.kt":     "kotlin",
		"UPPER.GO":   "go", // extension match is case-insensitive
		"Mixed.Py":   "python",
	}
	for name := range cases {
		writeFile(t, root, name, "x")
	}

	files, err := scanner.Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}

	got := scannedRel(t, root, files)
	var want []string
	for name, lang := range cases {
		want = append(want, name+" => "+lang)
	}
	sort.Strings(want)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("scanned files mismatch\n got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	// Every detected language must have an adapter in the registry.
	for _, f := range files {
		if _, ok := adapters.Registry[f.Language]; !ok {
			t.Errorf("scanner language %q has no adapter", f.Language)
		}
	}
}

func TestScanner_SkipsUnsupportedFiles(t *testing.T) {
	root := chdirTemp(t)
	writeConfig(t, "ignore:\n  - node_modules\n")
	for _, name := range []string{"README.md", "data.json", "Makefile", "notes.txt", "style.css", "noext"} {
		writeFile(t, root, name, "x")
	}

	files, err := scanner.Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(files) != 0 {
		t.Errorf("expected no files for unsupported extensions, got %v", scannedRel(t, root, files))
	}
}

func TestScanner_IgnoredDirectoriesAtAnyDepth(t *testing.T) {
	root := chdirTemp(t)
	writeConfig(t, "ignore:\n  - node_modules\n  - vendor\n  - .git\n")

	writeFile(t, root, "src/ok.go", "x")
	writeFile(t, root, "node_modules/pkg/index.js", "x")
	writeFile(t, root, "vendor/lib/a.go", "x")
	writeFile(t, root, "pkg/vendor/b.go", "x")
	writeFile(t, root, ".git/hooks/c.py", "x")

	files, err := scanner.Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	got := scannedRel(t, root, files)
	want := []string{"src/ok.go => go"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestScanner_DefaultConfigIgnores(t *testing.T) {
	root := chdirTemp(t)
	created, err := config.CreateDefault()
	if err != nil || !created {
		t.Fatalf("CreateDefault: created=%v err=%v", created, err)
	}

	writeFile(t, root, "main.go", "x")
	writeFile(t, root, "dist/bundle.js", "x")
	writeFile(t, root, "build/gen.go", "x")
	writeFile(t, root, "node_modules/dep/i.js", "x")
	writeFile(t, root, ".codegraph/extra.py", "x")

	files, err := scanner.Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	got := scannedRel(t, root, files)
	want := []string{"main.go => go"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestScanner_HashIsSHA256OfContent(t *testing.T) {
	root := chdirTemp(t)
	writeConfig(t, "ignore: []\n")
	writeFile(t, root, "hello.go", "hello")

	files, err := scanner.Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	const wantHash = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	if files[0].Hash != wantHash {
		t.Errorf("hash = %s, want %s", files[0].Hash, wantHash)
	}
}

func TestScanner_HashChangesWithContent(t *testing.T) {
	root := chdirTemp(t)
	writeConfig(t, "ignore: []\n")
	writeFile(t, root, "a.py", "print(1)")
	first, err := scanner.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "a.py", "print(2)")
	second, err := scanner.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if first[0].Hash == second[0].Hash {
		t.Error("expected hash to change when content changes")
	}
}

func TestScanner_PathsAreWalkPaths(t *testing.T) {
	root := chdirTemp(t)
	writeConfig(t, "ignore: []\n")
	writeFile(t, root, "pkg/sub/x.rb", "x")

	files, err := scanner.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	if want := filepath.Join(root, "pkg", "sub", "x.rb"); files[0].Path != want {
		t.Errorf("Path = %s, want %s", files[0].Path, want)
	}
	if files[0].Language != "ruby" {
		t.Errorf("Language = %s, want ruby", files[0].Language)
	}
}

func TestScanner_MissingConfigReturnsError(t *testing.T) {
	root := chdirTemp(t)
	writeFile(t, root, "main.go", "x")

	if _, err := scanner.Scan(root); err == nil {
		t.Error("expected an error when no config file exists")
	}
}

// BUG: the ignore list is compared against the root directory's own name too,
// so scanning a project whose root is named like an ignored entry (e.g. "dist")
// returns zero files.
func TestScanner_BUG_IgnoredRootName(t *testing.T) {
	t.Skip("BUG: scanner skips the walk root when its base name is in the ignore list")

	parent := chdirTemp(t)
	root := filepath.Join(parent, "dist")
	writeConfig(t, "ignore:\n  - dist\n")
	writeFile(t, root, "main.go", "x")

	files, err := scanner.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Errorf("expected main.go to be scanned, got %v", scannedRel(t, root, files))
	}
}

// BUG: the `languages` key in config is loaded but never applied; the scanner
// indexes every supported extension regardless of configuration.
func TestScanner_BUG_LanguagesFilterIgnored(t *testing.T) {
	t.Skip("BUG: config.languages is not applied by the scanner")

	root := chdirTemp(t)
	writeConfig(t, "ignore: []\nlanguages:\n  - go\n")
	writeFile(t, root, "main.go", "x")
	writeFile(t, root, "app.py", "x")

	files, err := scanner.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	got := scannedRel(t, root, files)
	if strings.Join(got, ",") != "main.go => go" {
		t.Errorf("expected only go files, got %v", got)
	}
}
