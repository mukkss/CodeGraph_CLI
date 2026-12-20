package unit

import (
	"context"
	"sort"
	"strings"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/adapters"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
)

var registeredLanguages = []string{
	"c", "cpp", "csharp", "go", "java", "javascript", "kotlin", "python", "ruby", "rust", "typescript",
}

func TestAdapterRegistry_Languages(t *testing.T) {
	var got []string
	for lang := range adapters.Registry {
		got = append(got, lang)
	}
	sort.Strings(got)
	if strings.Join(got, ",") != strings.Join(registeredLanguages, ",") {
		t.Errorf("registry languages mismatch\n got: %v\nwant: %v", got, registeredLanguages)
	}
}

func TestAdapterRegistry_LookupByName(t *testing.T) {
	for _, lang := range registeredLanguages {
		factory, ok := adapters.Registry[lang]
		if !ok || factory == nil {
			t.Errorf("no factory for %s", lang)
			continue
		}
		a := factory()
		if a == nil {
			t.Errorf("factory for %s returned nil", lang)
			continue
		}
		if a.Language() == nil {
			t.Errorf("adapter for %s has nil tree-sitter language", lang)
		}
	}

	if _, ok := adapters.Registry["cobol"]; ok {
		t.Error("cobol should not be registered")
	}
}

func TestAdapterRegistry_JavaScriptUsesTypeScriptAdapter(t *testing.T) {
	js := adapters.Registry["javascript"]()
	ts := adapters.Registry["typescript"]()
	if _, ok := js.(*adapters.TypeScriptAdapter); !ok {
		t.Errorf("javascript adapter is %T, want *TypeScriptAdapter", js)
	}
	if _, ok := ts.(*adapters.TypeScriptAdapter); !ok {
		t.Errorf("typescript adapter is %T, want *TypeScriptAdapter", ts)
	}
}

func TestAdapterRegistry_RegisterAllWiresEngine(t *testing.T) {
	e := parser.NewEngine()
	adapters.RegisterAll(e)

	for _, lang := range registeredLanguages {
		_, _, err := e.Parse(context.Background(), lang, "empty", []byte(""))
		if err != nil {
			t.Errorf("engine rejected registered language %s: %v", lang, err)
		}
	}
}

func TestAdapterNormalizeSymbolName(t *testing.T) {
	tests := []struct {
		lang, raw, want string
	}{
		// Generic stripping for java/kotlin/csharp
		{"java", "List<String>", "List"},
		{"java", "  Map<K, V>  ", "Map"},
		{"kotlin", "Box<T>", "Box"},
		{"csharp", "Dictionary<string,int>", "Dictionary"},
		{"java", "<T>", "<T>"}, // leading '<' is not a generic suffix
		{"java", "", ""},
		{"java", "   ", ""},

		// C++ template stripping, namespaces preserved
		{"cpp", "std::vector<int>", "std::vector"},
		{"cpp", "vector<int>", "vector"},
		{"cpp", "std::string", "std::string"},

		// Ruby self. prefix
		{"ruby", "self.create", "create"},
		{"ruby", "Foo.create", "Foo.create"},
		{"ruby", "self.self.x", "self.x"},

		// Python self./cls. prefixes
		{"python", "self.run", "run"},
		{"python", "cls.make", "make"},
		{"python", "obj.run", "obj.run"},
		{"python", "self.cls.x", "x"},

		// Languages without special rules only trim whitespace
		{"go", "Foo<T>", "Foo<T>"},
		{"typescript", "Box<T>", "Box<T>"},
		{"unknown", "X<Y>", "X<Y>"},
	}

	for _, tt := range tests {
		got := adapters.NormalizeSymbolName(tt.lang, tt.raw)
		if got != tt.want {
			t.Errorf("NormalizeSymbolName(%q, %q) = %q, want %q", tt.lang, tt.raw, got, tt.want)
		}
	}
}

func TestAdapterDefaultParseOptions(t *testing.T) {
	opts := adapters.DefaultParseOptions()
	if opts.MaxDepth != 150 {
		t.Errorf("MaxDepth = %d, want 150", opts.MaxDepth)
	}
	if opts.MaxFileSize != 2*1024*1024 {
		t.Errorf("MaxFileSize = %d, want 2MiB", opts.MaxFileSize)
	}
}

func TestAdapterBaseWalk_MaxDepthLimitsSymbols(t *testing.T) {
	// Python uses the BaseAdapter walker, which honours MaxDepth.
	a := adapters.NewPythonAdapter()
	a.Opts.MaxDepth = 1

	e := parser.NewEngine()
	e.RegisterAdapter("python", a)

	symbols, _, err := e.Parse(context.Background(), "python", "d.py",
		[]byte("class A:\n    def m(self):\n        pass\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	got := symbolSet(symbols)
	if strings.Join(got, ",") != "A:class" {
		t.Errorf("with MaxDepth=1 expected only class A, got %v", got)
	}
}

// BUG: GoAdapter overrides ExtractSymbols with its own recursive walker that
// never checks ParseOptions.MaxDepth, so the depth safeguard does not apply.
func TestAdapterGo_BUG_MaxDepthIgnored(t *testing.T) {
	t.Skip("BUG: GoAdapter.extractFromNode ignores ParseOptions.MaxDepth")

	a := adapters.NewGoAdapter()
	a.Opts.MaxDepth = 1
	e := parser.NewEngine()
	e.RegisterAdapter("go", a)

	symbols, _, err := e.Parse(context.Background(), "go", "d.go",
		[]byte("package p\nfunc A() { func() { }() }\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(symbols) != 0 {
		t.Errorf("expected MaxDepth=1 to cut off all symbols, got %v", symbolSet(symbols))
	}
}

func TestAdapterCustomConfigTables(t *testing.T) {
	// The table-driven configs are the contract new adapters rely on.
	cfgs := map[string]func() adapters.LangConfig{
		"c":    func() adapters.LangConfig { return adapters.NewCAdapter().Config },
		"java": func() adapters.LangConfig { return adapters.NewJavaAdapter().Config },
		"ruby": func() adapters.LangConfig { return adapters.NewRubyAdapter().Config },
	}
	for lang, cfg := range cfgs {
		c := cfg()
		if !c.SupportsImports {
			t.Errorf("%s: expected SupportsImports=true", lang)
		}
		if len(c.SymbolRules) == 0 || len(c.CallRules) == 0 {
			t.Errorf("%s: expected symbol and call rules", lang)
		}
	}
	if c := adapters.NewRubyAdapter().Config; len(c.ImportRules) != 0 {
		t.Errorf("ruby import rules are handled by calls, want none, got %d", len(c.ImportRules))
	}
}
