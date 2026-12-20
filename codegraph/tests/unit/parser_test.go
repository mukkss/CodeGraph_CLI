package unit

import (
	"context"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/adapters"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	"github.com/mukkss/CodeGraph_CLI/codegraph/tests/testutil"
)

// newTestEngine returns an engine with every registered adapter wired in.
func newTestEngine() *parser.Engine {
	e := parser.NewEngine()
	adapters.RegisterAll(e)
	return e
}

// parseFixture reads tests/testdata/<fixture> and parses it as lang.
func parseFixture(t *testing.T, e *parser.Engine, lang, fixture string) ([]parser.Symbol, []parser.Call) {
	t.Helper()
	content, err := os.ReadFile(testutil.GetFixturePath(t, fixture))
	if err != nil {
		t.Fatalf("failed to read fixture %s: %v", fixture, err)
	}
	symbols, calls, err := e.Parse(context.Background(), lang, fixture, content)
	if err != nil {
		t.Fatalf("parse failed for %s (%s): %v", fixture, lang, err)
	}
	return symbols, calls
}

// symbolSet returns the unique "name:kind" pairs of symbols, sorted.
func symbolSet(symbols []parser.Symbol) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range symbols {
		key := s.Name + ":" + string(s.Kind)
		if !seen[key] {
			seen[key] = true
			out = append(out, key)
		}
	}
	sort.Strings(out)
	return out
}

func sortedCopy(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

func hasCall(calls []parser.Call, caller, callee string) bool {
	for _, c := range calls {
		if c.Caller == caller && c.Callee == callee {
			return true
		}
	}
	return false
}

func TestParser_MultiLanguageFixtures(t *testing.T) {
	tests := []struct {
		lang     string
		fixture  string
		minSyms  int
		minCalls int
		required []string // symbol names that must be present
	}{
		{"go", "sample_go.go", 5, 1, []string{"User", "CreateUser"}},
		{"python", "sample_python.py", 5, 2, []string{"AuthService", "process_request"}},
		{"typescript", "sample_typescript.ts", 4, 1, []string{"UserService", "handleGetUser"}},
		{"java", "sample_java.java", 3, 1, []string{"Calculator", "add"}},
		{"rust", "sample_rust.rs", 4, 1, []string{"Point", "main"}},
		{"c", "sample_c.c", 3, 1, []string{"User", "main"}},
		{"cpp", "sample_cpp.cpp", 5, 1, []string{"Engine", "main", "start"}},
		{"csharp", "sample_csharp.cs", 3, 1, []string{"Service", "Run"}},
		{"ruby", "sample_ruby.rb", 4, 1, []string{"Logger", "log"}},
		{"kotlin", "sample_kotlin.kt", 4, 1, []string{"App", "main"}},
		{"php", "sample_php.php", 8, 3, []string{"UserService", "find", "helper"}},
	}

	engine := newTestEngine()

	for _, tt := range tests {
		t.Run(tt.lang, func(t *testing.T) {
			symbols, calls := parseFixture(t, engine, tt.lang, tt.fixture)

			if len(symbols) < tt.minSyms {
				t.Errorf("expected at least %d symbols for %s, got %d", tt.minSyms, tt.lang, len(symbols))
			}

			if len(calls) < tt.minCalls {
				t.Errorf("expected at least %d calls for %s, got %d", tt.minCalls, tt.lang, len(calls))
			}

			for _, req := range tt.required {
				found := false
				for _, s := range symbols {
					if s.Name == req {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("required symbol %s not found in %s", req, tt.lang)
				}
			}
		})
	}
}

// TestParser_SymbolsPerFixture pins the exact set of (name, kind) symbols
// extracted from each sample fixture. Duplicate entries are collapsed.
func TestParser_SymbolsPerFixture(t *testing.T) {
	tests := []struct {
		lang    string
		fixture string
		want    []string
	}{
		{"go", "sample_go.go", []string{
			"CreateUser:function", "FindByID:method", "InMemoryRepo:struct",
			"NewInMemoryRepo:function", "Save:method", "User:struct", "UserRepository:interface",
		}},
		{"python", "sample_python.py", []string{
			"AuthService:class", "BaseService:class", "__init__:function", "_log_action:function",
			"_validate_token:function", "authenticate:function", "create_auth_service:function",
			"guarded_process:function", "process_request:function", "start:function", "wrapper:function",
		}},
		{"typescript", "sample_typescript.ts", []string{
			"UserData:interface", "UserRepository:class", "UserService:class", "createUser:method", "findById:method",
			"getUser:method", "handleGetUser:function", "save:method",
		}},
		{"java", "sample_java.java", []string{
			"Calculator:class", "Calculator:method", "Computable:interface", "add:method", "compute:method", "helper:method",
		}},
		{"rust", "sample_rust.rs", []string{
			"Point:class", "Point:struct", "distance:function", "helper:function", "main:function", "new:function",
		}},
		{"c", "sample_c.c", []string{
			"User:struct", "main:function", "print_user:function",
		}},
		{"cpp", "sample_cpp.cpp", []string{
			"Data:struct", "Engine:class", "init:function", "main:function", "start:function",
		}},
		{"csharp", "sample_csharp.cs", []string{
			"IRepository:interface", "Log:method", "Run:method", "Save:method", "Service:class", "Service:method",
		}},
		{"ruby", "sample_ruby.rb", []string{
			"Logger:class", "Utils:module", "format:method", "initialize:method", "log:method",
		}},
		{"kotlin", "sample_kotlin.kt", []string{
			"App:class", "Config:class", "main:function", "process:function", "start:function",
		}},
		{"php", "sample_php.php", []string{
			"Loggable:class", "Repository:interface", "Status:class", "UserService:class", "find:method",
			"helper:function", "label:method", "load:method", "log:method", "main:function",
		}},
	}

	engine := newTestEngine()
	for _, tt := range tests {
		t.Run(tt.lang, func(t *testing.T) {
			symbols, _ := parseFixture(t, engine, tt.lang, tt.fixture)
			got := symbolSet(symbols)
			want := sortedCopy(tt.want)
			if strings.Join(got, ",") != strings.Join(want, ",") {
				t.Errorf("symbol set mismatch for %s\n got: %v\nwant: %v", tt.lang, got, want)
			}
		})
	}
}

// TestParser_CallsPerFixture checks representative caller -> callee edges.
// Only edges whose caller name matches the symbol name are listed here
// (C/C++ caller names are a known bug, see TestParser_BUG_CCallerNames).
func TestParser_CallsPerFixture(t *testing.T) {
	tests := []struct {
		lang    string
		fixture string
		pairs   [][2]string
	}{
		{"go", "sample_go.go", [][2]string{
			{"CreateUser", "Save"}, {"NewInMemoryRepo", "make"}, {"Save", "Printf"}, {"FindByID", "New"},
		}},
		{"python", "sample_python.py", [][2]string{
			{"authenticate", "_validate_token"}, {"process_request", "authenticate"},
			{"guarded_process", "process_request"}, {"create_auth_service", "AuthService"}, {"start", "print"},
		}},
		{"typescript", "sample_typescript.ts", [][2]string{
			{"getUser", "findById"}, {"createUser", "save"}, {"handleGetUser", "getUser"}, {"save", "set"},
		}},
		{"java", "sample_java.java", [][2]string{{"add", "helper"}}},
		{"rust", "sample_rust.rs", [][2]string{{"main", "new"}}},
		{"csharp", "sample_csharp.cs", [][2]string{{"Run", "Log"}, {"Run", "Console.WriteLine"}}},
		{"ruby", "sample_ruby.rb", [][2]string{{"log", "format"}, {"log", "puts"}, {"format", "upcase"}}},
		{"kotlin", "sample_kotlin.kt", [][2]string{{"start", "process"}, {"main", "start"}, {"main", "App"}}},
		{"php", "sample_php.php", [][2]string{
			{"find", "log"}, {"find", "load"}, {"load", "helper"}, {"main", "find"}, {"main", "helper"},
			{"load", "from"}, {"main", "format"},
		}},
	}

	engine := newTestEngine()
	for _, tt := range tests {
		t.Run(tt.lang, func(t *testing.T) {
			_, calls := parseFixture(t, engine, tt.lang, tt.fixture)
			for _, p := range tt.pairs {
				if !hasCall(calls, p[0], p[1]) {
					t.Errorf("expected call %s -> %s in %s; calls: %+v", p[0], p[1], tt.lang, calls)
				}
			}
		})
	}
}

// TestParser_TopLevelCallsDropped documents that calls outside any function
// scope (module-level code) are not emitted.
func TestParser_TopLevelCallsDropped(t *testing.T) {
	engine := newTestEngine()
	src := []byte("import os\nx = 1\nf()\ndef f():\n    pass\n")
	_, calls, err := engine.Parse(context.Background(), "python", "m.py", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	for _, c := range calls {
		if c.Callee == "f" {
			t.Errorf("module-level call to f should not be recorded, got %+v", c)
		}
	}
}

func TestParser_GoMethodParentName(t *testing.T) {
	engine := newTestEngine()
	symbols, _ := parseFixture(t, engine, "go", "sample_go.go")

	parents := map[string]string{}
	for _, s := range symbols {
		if s.Kind == parser.KindMethod {
			parents[s.Name] = s.ParentName
		}
	}
	for _, name := range []string{"FindByID", "Save"} {
		if parents[name] != "InMemoryRepo" {
			t.Errorf("method %s: want ParentName InMemoryRepo, got %q", name, parents[name])
		}
	}
}

func TestParser_PHPMethodParentName(t *testing.T) {
	engine := newTestEngine()
	symbols, _ := parseFixture(t, engine, "php", "sample_php.php")

	parents := map[string]string{}
	for _, s := range symbols {
		if s.Kind == parser.KindMethod {
			parents[s.Name] = s.ParentName
		}
	}
	want := map[string]string{"find": "UserService", "load": "UserService", "log": "Loggable", "label": "Status"}
	for name, parent := range want {
		if parents[name] != parent {
			t.Errorf("method %s: want ParentName %s, got %q", name, parent, parents[name])
		}
	}
}

// TestParser_PHPCalleeNames checks that qualified, static and nullsafe calls
// are recorded under their final name segment, with no namespace or receiver
// text left in the callee.
func TestParser_PHPCalleeNames(t *testing.T) {
	engine := newTestEngine()
	_, calls := parseFixture(t, engine, "php", "sample_php.php")

	for _, c := range calls {
		if strings.ContainsAny(c.Callee, `\:$>-`) {
			t.Errorf("callee %q should be a bare name, caller %s", c.Callee, c.Caller)
		}
	}

	// Namespaced call \App\helper(3) in main must link to helper, not \App\helper.
	// Util\format(5) must link to format.
	// Nullsafe $svc?->find(4) must link to find.
	count := map[string]int{}
	for _, c := range calls {
		if c.Caller == "main" {
			count[c.Callee]++
		}
	}
	if count["helper"] != 2 {
		t.Errorf("main -> helper: want 2 call sites (plain and \\App\\helper), got %d", count["helper"])
	}
	if count["find"] != 2 {
		t.Errorf("main -> find: want 2 call sites (-> and ?->), got %d", count["find"])
	}
	if count["format"] != 1 {
		t.Errorf("main -> format: want 1 call site (Util\\format), got %d", count["format"])
	}
	if !hasCall(calls, "load", "from") {
		t.Errorf("expected static call Status::from recorded as load -> from; calls: %+v", calls)
	}
}

func TestParser_RangeMatchesLine(t *testing.T) {
	engine := newTestEngine()
	symbols, _ := parseFixture(t, engine, "go", "sample_go.go")
	for _, s := range symbols {
		if s.Line != s.Range.StartLine {
			t.Errorf("%s: Line %d != Range.StartLine %d", s.Name, s.Line, s.Range.StartLine)
		}
		if s.Range.EndLine < s.Range.StartLine {
			t.Errorf("%s: EndLine %d before StartLine %d", s.Name, s.Range.EndLine, s.Range.StartLine)
		}
	}
}

func TestParser_EmptySource(t *testing.T) {
	engine := newTestEngine()
	symbols, calls, err := engine.Parse(context.Background(), "go", "empty.go", []byte(""))
	if err != nil {
		t.Fatalf("unexpected error for empty source: %v", err)
	}
	if len(symbols) != 0 || len(calls) != 0 {
		t.Errorf("expected no symbols/calls for empty source, got %d/%d", len(symbols), len(calls))
	}
}

func TestParser_UnsupportedLanguage(t *testing.T) {
	engine := newTestEngine()
	symbols, calls, err := engine.Parse(context.Background(), "cobol", "x.cob", []byte("IDENTIFICATION DIVISION."))
	if err == nil {
		t.Fatal("expected error for unsupported language")
	}
	if !strings.Contains(err.Error(), "unsupported language") {
		t.Errorf("unexpected error text: %v", err)
	}
	if symbols != nil || calls != nil {
		t.Errorf("expected nil results on error, got %v / %v", symbols, calls)
	}
}

func TestCrossLanguageConsistency(t *testing.T) {
	// Equivalent logic in Go and Java
	goCode := `package main
	func main() {
		worker()
	}
	func worker() {}`

	javaCode := `public class Main {
		public static void main(String[] args) {
			worker();
		}
		public static void worker() {}
	}`

	engine := parser.NewEngine()
	adapters.RegisterAll(engine)

	ctx := context.Background()

	// Parse Go
	goSyms, goCalls, _ := engine.Parse(ctx, "go", "test.go", []byte(goCode))
	// Parse Java
	javaSyms, javaCalls, _ := engine.Parse(ctx, "java", "Main.java", []byte(javaCode))

	// Both should have at least 2 symbols (main, worker) and 1 call (main -> worker)
	if len(goSyms) < 2 || len(javaSyms) < 2 {
		t.Errorf("Expected 2+ symbols. Go: %d, Java: %d", len(goSyms), len(javaSyms))
	}
	if len(goCalls) < 1 || len(javaCalls) < 1 {
		t.Errorf("Expected 1+ call. Go: %d, Java: %d", len(goCalls), len(javaCalls))
	}
}

// --- Known bugs: each test documents the desired behavior and is skipped. ---

// BUG: C/C++ FuncScope uses NameField "declarator", so caller names carry the
// whole declarator text ("main()", "print_user(struct User* u)") instead of
// the function name. Calls therefore never join to their symbol.
func TestParser_BUG_CCallerNames(t *testing.T) {

	engine := newTestEngine()
	_, calls := parseFixture(t, engine, "c", "sample_c.c")
	if !hasCall(calls, "main", "print_user") {
		t.Errorf("expected call main -> print_user, got %+v", calls)
	}
}

// BUG: Go type_declaration only inspects NamedChild(0), so every spec after
// the first in a grouped `type ( ... )` block is dropped.
func TestParser_BUG_GoGroupedTypeDecl(t *testing.T) {

	engine := newTestEngine()
	src := []byte("package p\ntype (\n\tA struct{}\n\tB int\n)\n")
	symbols, _, err := engine.Parse(context.Background(), "go", "p.go", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	got := symbolSet(symbols)
	want := []string{"A:struct", "B:struct"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("got %v want %v", got, want)
	}
}

// BUG: C struct_specifier matches type references (e.g. `struct User u;`), so
// the same struct is reported once per reference rather than once per definition.
func TestParser_BUG_CStructReferencesNotDefinitions(t *testing.T) {

	engine := newTestEngine()
	symbols, _ := parseFixture(t, engine, "c", "sample_c.c")
	count := 0
	for _, s := range symbols {
		if s.Name == "User" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("expected User to be recorded once, got %d", count)
	}
}

// BUG: ParentName is only populated for Go methods. Python, Java, C#, Kotlin,
// and TypeScript methods leave ParentName empty even though the field is
// documented as the enclosing class.
func TestParser_BUG_PythonMethodParentName(t *testing.T) {

	engine := newTestEngine()
	symbols, _ := parseFixture(t, engine, "python", "sample_python.py")
	for _, s := range symbols {
		if s.Name == "authenticate" && s.ParentName != "AuthService" {
			t.Errorf("authenticate: want ParentName AuthService, got %q", s.ParentName)
		}
	}
}

// BUG: TypeScriptAdapter.walkSymbols ignores its SymbolRules table and has a
// hard-coded switch that never handles interface_declaration, so interfaces
// such as UserData in sample_typescript.ts are not extracted.
func TestParser_BUG_TypeScriptInterfaceMissing(t *testing.T) {

	engine := newTestEngine()
	symbols, _ := parseFixture(t, engine, "typescript", "sample_typescript.ts")
	found := false
	for _, s := range symbols {
		if s.Name == "UserData" && s.Kind == parser.KindInterface {
			found = true
		}
	}
	if !found {
		t.Errorf("expected interface UserData:interface")
	}
}

// BUG: Rust method calls keep the receiver ("self.helper", "p.distance") as the
// callee, so they will not resolve to the method symbol "helper"/"distance".
func TestParser_BUG_RustMethodCalleeReceiver(t *testing.T) {

	engine := newTestEngine()
	_, calls := parseFixture(t, engine, "rust", "sample_rust.rs")
	if !hasCall(calls, "distance", "helper") {
		t.Errorf("expected distance -> helper, got %+v", calls)
	}
}
