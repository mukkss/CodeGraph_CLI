package unit

import (
	"reflect"
	"strings"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/scanner"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/watch"
)

// scanWithLanguages writes one file per language in a temp project, sets the
// configured languages (nil means the empty list), and returns the scanned paths.
func scanWithLanguages(t *testing.T, langs []string) []string {
	t.Helper()
	root := chdirTemp(t)
	writeFile(t, root, "main.go", "package main\n")
	writeFile(t, root, "svc.ts", "export const x = 1;\n")
	writeFile(t, root, "app.py", "x = 1\n")
	writeFile(t, root, "index.js", "const x = 1;\n")
	if len(langs) == 0 {
		writeConfig(t, "languages: []\n")
	} else {
		var b strings.Builder
		b.WriteString("languages:\n")
		for _, l := range langs {
			b.WriteString("  - \"" + l + "\"\n")
		}
		writeConfig(t, b.String())
	}
	files, err := scanner.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	return scannedRel(t, root, files)
}

func TestLanguageNames_CaseTrimAndAliases(t *testing.T) {
	cases := []struct {
		entry string
		want  []string
	}{
		{"Go", []string{"main.go => go"}},
		{"go", []string{"main.go => go"}},
		{" JS ", []string{"index.js => javascript"}},
		{"ts", []string{"svc.ts => typescript"}},
		{"golang", []string{"main.go => go"}},
		{"Py", []string{"app.py => python"}},
	}
	for _, tc := range cases {
		got := scanWithLanguages(t, []string{tc.entry})
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q: got %v, want %v", tc.entry, got, tc.want)
		}
	}
}

func TestLanguageNames_UnknownWarnsAndIndexesNothing(t *testing.T) {
	allowed, warnings := scanner.ResolveLanguages([]string{"cobol"})
	if len(allowed) != 0 {
		t.Errorf("unknown entry should allow nothing, got %v", allowed)
	}
	if len(warnings) != 1 {
		t.Fatalf("want 1 warning, got %v", warnings)
	}
	if !strings.Contains(warnings[0], `"cobol"`) || !strings.Contains(warnings[0], "javascript") {
		t.Errorf("warning should name the entry and list valid names: %s", warnings[0])
	}
	if got := scanWithLanguages(t, []string{"cobol"}); len(got) != 0 {
		t.Errorf("unknown language should index nothing, got %v", got)
	}
}

func TestLanguageNames_EmptyListIndexesAll(t *testing.T) {
	allowed, warnings := scanner.ResolveLanguages(nil)
	if allowed != nil || warnings != nil {
		t.Errorf("empty list should mean all languages, got %v %v", allowed, warnings)
	}
	if got := scanWithLanguages(t, nil); len(got) != 4 {
		t.Errorf("empty list should index all 4 files, got %v", got)
	}
}

func TestLanguageNames_WatchAndScannerAgree(t *testing.T) {
	supported := watch.SupportedExtensions()
	for _, langs := range [][]string{nil, {"Go"}, {" TS ", "py"}, {"cobol"}} {
		allowedLangs, _ := scanner.ResolveLanguages(langs)
		want := map[string]bool{}
		for ext, lang := range scanner.Extensions() {
			if !supported[ext] {
				continue
			}
			if allowedLangs == nil || allowedLangs[lang] {
				want[ext] = true
			}
		}
		if got := watch.ExtensionsFor(langs); !reflect.DeepEqual(got, want) {
			t.Errorf("langs %v: watch %v != scanner %v", langs, got, want)
		}
	}
}
