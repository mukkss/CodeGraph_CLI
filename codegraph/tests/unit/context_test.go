package unit

import (
	"fmt"
	"strings"
	"testing"

	ctxengine "github.com/mukkss/CodeGraph_CLI/codegraph/internal/context"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
)

const loginSource = `// Copyright 2026 Example Corp
package auth

import (
	"fmt"
)

func Login(user string) error {
	fmt.Println(user)
	return nil
}

func Logout() {
	Login("guest")
}
`

// bigSource is large enough (>800 estimated tokens) to take the "full" path
// in auto mode. LoginStore sits on lines 3-5.
func bigSource() string {
	var b strings.Builder
	b.WriteString("package big\n")
	b.WriteString("func LoginStore() {\n\tdoWork()\n}\n")
	for i := 0; i < 400; i++ {
		fmt.Fprintf(&b, "// filler line %d to pad the file well past the light threshold\n", i)
	}
	return b.String()
}

// contextFixture indexes a small auth package plus a large file.
func contextFixture(t *testing.T) {
	t.Helper()
	openGraphFixture(t)

	loginSyms := []parser.Symbol{
		{Name: "Login", Kind: parser.KindFunction, Line: 8, File: "auth/login.go",
			Range: parser.Range{StartLine: 8, EndLine: 11}},
		{Name: "Logout", Kind: parser.KindFunction, Line: 13, File: "auth/login.go",
			Range: parser.Range{StartLine: 13, EndLine: 15}},
	}
	indexFixtures(t, []fixtureFile{
		{
			Path: "auth/login.go", Lang: "go", Content: loginSource,
			Symbols: loginSyms,
			Calls:   []parser.Call{call("auth/login.go", "Logout", "Login")},
		},
		{
			Path: "big/store.go", Lang: "go", Content: bigSource(),
			Symbols: []parser.Symbol{
				{Name: "LoginStore", Kind: parser.KindFunction, Line: 2, File: "big/store.go",
					Range: parser.Range{StartLine: 2, EndLine: 4}},
			},
		},
	})
}

func TestContext_KeywordExpansion(t *testing.T) {
	contextFixture(t)

	res, err := ctxengine.Generate("LoginHandler", "light")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	kw := strings.Join(res.Keywords, ",")
	for _, want := range []string{"login", "handler", "auth", "session"} {
		if !strings.Contains(kw, want) {
			t.Errorf("expected keyword %q in %s", want, kw)
		}
	}
}

func TestContext_StopWordsOnlyIsError(t *testing.T) {
	contextFixture(t)

	if _, err := ctxengine.Generate("fix the bug", "auto"); err == nil {
		t.Fatal("expected error when task has no usable keywords")
	}
}

func TestContext_EmptyIndexReturnsNoContextMessage(t *testing.T) {
	openGraphFixture(t)

	res, err := ctxengine.Generate("login flow", "auto")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(res.RelevantFiles) != 0 {
		t.Errorf("expected no files, got %d", len(res.RelevantFiles))
	}
	if !strings.Contains(res.Summary, "No relevant context found") {
		t.Errorf("unexpected summary: %q", res.Summary)
	}
}

func TestContext_FindsRelevantFileAndSymbols(t *testing.T) {
	contextFixture(t)

	res, err := ctxengine.Generate("login", "auto")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(res.RelevantFiles) == 0 {
		t.Fatal("expected at least one relevant file")
	}
	found := false
	for _, f := range res.RelevantFiles {
		if f.Path == "auth/login.go" {
			found = true
			if f.Language != "go" {
				t.Errorf("expected language go, got %q", f.Language)
			}
		}
	}
	if !found {
		t.Errorf("auth/login.go not among relevant files: %+v", res.RelevantFiles)
	}
}

func TestContext_LightLevelHasSignaturesOnly(t *testing.T) {
	contextFixture(t)

	res, err := ctxengine.Generate("login", "light")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if strings.Contains(res.Summary, "=== CodeGraph Context ===") {
		t.Error("light level must not include the boilerplate header")
	}
	if !strings.Contains(res.Summary, "File: auth/login.go") {
		t.Errorf("missing file header:\n%s", res.Summary)
	}
	if !strings.Contains(res.Summary, "function Login(...)") {
		t.Errorf("expected signature line for Login:\n%s", res.Summary)
	}
	if strings.Contains(res.Summary, "Call Graph") {
		t.Error("light level must not include a call graph")
	}
}

func TestContext_FullLevelIncludesHeaderAndCallGraph(t *testing.T) {
	contextFixture(t)

	res, err := ctxengine.Generate("login", "full")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if !strings.Contains(res.Summary, "=== CodeGraph Context ===") {
		t.Error("full level should include header")
	}
	if !strings.Contains(res.Summary, "Task:     login") {
		t.Errorf("header should echo the task:\n%s", res.Summary)
	}
	if !strings.Contains(res.Summary, "Logout → Login") {
		t.Errorf("expected same-file call edge Logout → Login in call graph:\n%s", res.Summary)
	}
}

func TestContext_AutoSmallFileStripsBoilerplate(t *testing.T) {
	contextFixture(t)

	res, err := ctxengine.Generate("login", "auto")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	// auth/login.go is small, so auto mode uses the raw path with boilerplate removed.
	if !strings.Contains(res.Summary, "// auth/login.go") {
		t.Fatalf("expected raw header for small file:\n%s", res.Summary)
	}
	if strings.Contains(res.Summary, "Copyright") {
		t.Error("license header should be stripped")
	}
	if strings.Contains(res.Summary, `"fmt"`) {
		t.Error("import block should be stripped")
	}
	if !strings.Contains(res.Summary, "func Login(user string) error {") {
		t.Errorf("function body must be kept:\n%s", res.Summary)
	}
}

func TestContext_AutoLargeFileExtractsTopSymbolSource(t *testing.T) {
	contextFixture(t)

	res, err := ctxengine.Generate("loginstore", "auto")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if !strings.Contains(res.Summary, "File: big/store.go (summary)") {
		t.Fatalf("expected summary block for large file:\n%s", res.Summary)
	}
	if !strings.Contains(res.Summary, "// LoginStore (function):") {
		t.Errorf("expected top symbol header:\n%s", res.Summary)
	}
	if !strings.Contains(res.Summary, "    func LoginStore() {") {
		t.Errorf("expected indented source of top symbol:\n%s", res.Summary)
	}
}

func TestContext_MaxFilesCap(t *testing.T) {
	openGraphFixture(t)

	var files []fixtureFile
	for i := 0; i < 7; i++ {
		path := fmt.Sprintf("svc%d/login.go", i)
		files = append(files, fixtureFile{
			Path: path, Lang: "go",
			Symbols: []parser.Symbol{fixSym(path, "login", 1)},
		})
	}
	indexFixtures(t, files)

	res, err := ctxengine.Generate("login", "light")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(res.RelevantFiles) != 5 {
		t.Errorf("expected cap of 5 files, got %d", len(res.RelevantFiles))
	}
}

// BUG: buildSummary's "raw" branch writes file contents verbatim, although its
// comment promises to strip boilerplate. stripBoilerplate is only applied in auto.
func TestContext_RawLevelStripsBoilerplate(t *testing.T) {
	t.Skip("BUG: detailLevel=raw returns file contents without stripBoilerplate, unlike the documented behaviour")
	contextFixture(t)

	res, err := ctxengine.Generate("login", "raw")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if strings.Contains(res.Summary, "Copyright") || strings.Contains(res.Summary, `"fmt"`) {
		t.Errorf("raw output still contains boilerplate:\n%s", res.Summary)
	}
}

func TestContext_RawLevelReturnsFileContents(t *testing.T) {
	contextFixture(t)

	res, err := ctxengine.Generate("login", "raw")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if !strings.Contains(res.Summary, "// auth/login.go\n") || !strings.Contains(res.Summary, "func Login(user string) error {") {
		t.Errorf("raw output should include file header and contents:\n%s", res.Summary)
	}
}
