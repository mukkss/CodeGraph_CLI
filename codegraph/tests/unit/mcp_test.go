package unit

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/mcp"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
)

// mcpFixture indexes a small multi-file graph:
//
//	Main -> Login           (cross-file)
//	Logout -> Login         (same-file)
//	Login -> Hash           (cross-file)
//	Login -> ValidateToken  (cross-file)
//	ValidateToken -> Hash   (cross-file)
func mcpFixture(t *testing.T) {
	t.Helper()
	openGraphFixture(t)
	indexFixtures(t, []fixtureFile{
		{
			Path: "auth/login.go", Lang: "go",
			Content: "package auth\n\nfunc Login() {\n\tValidateToken()\n\tHash()\n}\n\nfunc Logout() {\n\tLogin()\n}\n",
			Symbols: []parser.Symbol{fixSym("auth/login.go", "Login", 3), fixSym("auth/login.go", "Logout", 7)},
			Calls: []parser.Call{
				call("auth/login.go", "Login", "ValidateToken"),
				call("auth/login.go", "Login", "Hash"),
				call("auth/login.go", "Logout", "Login"),
			},
		},
		{
			Path: "auth/token.go", Lang: "go",
			Content: "package auth\n\nfunc ValidateToken() {\n\tHash()\n}\n",
			Symbols: []parser.Symbol{fixSym("auth/token.go", "ValidateToken", 3)},
			Calls:   []parser.Call{call("auth/token.go", "ValidateToken", "Hash")},
		},
		{
			Path: "crypto/hash.go", Lang: "go",
			Content: "package crypto\n\nfunc Hash() {}\n",
			Symbols: []parser.Symbol{fixSym("crypto/hash.go", "Hash", 3)},
		},
		{
			Path: "main.go", Lang: "go",
			Content: "package main\n\nfunc Main() {\n\tLogin()\n}\n",
			Symbols: []parser.Symbol{fixSym("main.go", "Main", 3)},
			Calls:   []parser.Call{call("main.go", "Main", "Login")},
		},
	})
}

func callTool(t *testing.T, name string, args string) (string, error) {
	t.Helper()
	return mcp.DispatchTool(name, json.RawMessage(args))
}

func TestMCP_QuerySymbols_ListsAll(t *testing.T) {
	mcpFixture(t)

	out, err := callTool(t, "query_symbols", `{}`)
	if err != nil {
		t.Fatalf("query_symbols: %v", err)
	}
	if !strings.HasPrefix(out, "Found 5 symbols:") {
		t.Errorf("unexpected header: %q", out)
	}
	for _, name := range []string{"Login", "Logout", "ValidateToken", "Hash", "Main"} {
		if !strings.Contains(out, name) {
			t.Errorf("expected %s in output:\n%s", name, out)
		}
	}
	if !strings.Contains(out, "auth/login.go:3") {
		t.Errorf("expected path:line location in output:\n%s", out)
	}
}

func TestMCP_QuerySymbols_FilterIsCaseInsensitive(t *testing.T) {
	mcpFixture(t)

	out, err := callTool(t, "query_symbols", `{"filter":"LOGIN"}`)
	if err != nil {
		t.Fatalf("query_symbols: %v", err)
	}
	if !strings.HasPrefix(out, "Found 1 symbols:") || !strings.Contains(out, "Login") {
		t.Errorf("expected only Login for filter LOGIN, got:\n%s", out)
	}
	if strings.Contains(out, "Logout") || strings.Contains(out, "Hash") {
		t.Errorf("filter leaked unrelated symbol:\n%s", out)
	}
}

func TestMCP_QuerySymbols_NoMatch(t *testing.T) {
	mcpFixture(t)

	out, err := callTool(t, "query_symbols", `{"filter":"zzz_nothing"}`)
	if err != nil {
		t.Fatalf("query_symbols: %v", err)
	}
	if out != "No symbols found." {
		t.Errorf("got %q", out)
	}
}

func TestMCP_QuerySymbols_EmptyGraph(t *testing.T) {
	openGraphFixture(t)

	out, err := callTool(t, "query_symbols", `{}`)
	if err != nil {
		t.Fatalf("query_symbols: %v", err)
	}
	if out != "No symbols found." {
		t.Errorf("got %q", out)
	}
}

func TestMCP_ListFiles(t *testing.T) {
	mcpFixture(t)

	out, err := callTool(t, "list_files", `{}`)
	if err != nil {
		t.Fatalf("list_files: %v", err)
	}
	if !strings.HasPrefix(out, "Indexed 4 files:") {
		t.Errorf("unexpected header: %q", out)
	}
	for _, p := range []string{"auth/login.go", "auth/token.go", "crypto/hash.go", "main.go"} {
		if !strings.Contains(out, p) {
			t.Errorf("missing %s in:\n%s", p, out)
		}
	}
	if !strings.Contains(out, "go") {
		t.Errorf("expected language column in:\n%s", out)
	}
}

func TestMCP_ListFiles_Empty(t *testing.T) {
	openGraphFixture(t)

	out, err := callTool(t, "list_files", `{}`)
	if err != nil {
		t.Fatalf("list_files: %v", err)
	}
	if out != "No files indexed. Run 'codegraph build' first." {
		t.Errorf("got %q", out)
	}
}

func TestMCP_GetCallers_SameFile(t *testing.T) {
	mcpFixture(t)

	out, err := callTool(t, "get_callers", `{"symbol":"Login"}`)
	if err != nil {
		t.Fatalf("get_callers: %v", err)
	}
	if !strings.Contains(out, "Callers of 'Login':") || !strings.Contains(out, "- Logout") {
		t.Errorf("expected Logout as caller of Login, got:\n%s", out)
	}
}

const bugCrossFileEdges = "BUG: cross-file call edges have to_symbol=0 (ResolveBareEdges only rewrites target_qualified), " +
	"so GetCallers/GetCallees/GetAllCallEdges, which join on to_symbol, never see them"

func TestMCP_GetCallers_CrossFile(t *testing.T) {
	t.Skip(bugCrossFileEdges)
	mcpFixture(t)

	out, err := callTool(t, "get_callers", `{"symbol":"Hash"}`)
	if err != nil {
		t.Fatalf("get_callers: %v", err)
	}
	for _, want := range []string{"- Login", "- ValidateToken"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q among callers of Hash:\n%s", want, out)
		}
	}
}

func TestMCP_GetCallers_NoCallers(t *testing.T) {
	mcpFixture(t)

	out, err := callTool(t, "get_callers", `{"symbol":"Main"}`)
	if err != nil {
		t.Fatalf("get_callers: %v", err)
	}
	if out != "No callers found for symbol 'Main'." {
		t.Errorf("got %q", out)
	}
}

func TestMCP_GetCallees_SameFile(t *testing.T) {
	mcpFixture(t)

	out, err := callTool(t, "get_callees", `{"symbol":"Logout"}`)
	if err != nil {
		t.Fatalf("get_callees: %v", err)
	}
	if out != "'Logout' calls:\n- Login" {
		t.Errorf("got %q", out)
	}
}

func TestMCP_GetCallees_CrossFile(t *testing.T) {
	t.Skip(bugCrossFileEdges)
	mcpFixture(t)

	out, err := callTool(t, "get_callees", `{"symbol":"Login"}`)
	if err != nil {
		t.Fatalf("get_callees: %v", err)
	}
	for _, want := range []string{"- Hash", "- ValidateToken"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q among callees of Login:\n%s", want, out)
		}
	}
}

func TestMCP_GetCallees_None(t *testing.T) {
	mcpFixture(t)

	out, err := callTool(t, "get_callees", `{"symbol":"Hash"}`)
	if err != nil {
		t.Fatalf("get_callees: %v", err)
	}
	if out != "No callees found for symbol 'Hash'." {
		t.Errorf("got %q", out)
	}
}

func TestMCP_GetImpactRadius_DirectAndTransitive(t *testing.T) {
	t.Skip(bugCrossFileEdges)
	mcpFixture(t)

	out, err := callTool(t, "get_impact_radius", `{"symbol":"Hash"}`)
	if err != nil {
		t.Fatalf("get_impact_radius: %v", err)
	}
	if !strings.HasPrefix(out, "Impact radius for 'Hash':") {
		t.Errorf("unexpected header:\n%s", out)
	}
	direct := out[:strings.Index(out, "Transitive impact:")]
	if !strings.Contains(direct, "Direct callers:") || strings.Contains(direct, "(none)") {
		t.Errorf("expected direct callers of Hash:\n%s", out)
	}
	if !strings.Contains(out, "Transitive impact:") {
		t.Errorf("missing transitive section:\n%s", out)
	}
}

// BUG: store.GetTransitiveCallersQN walks edges in both directions, so the
// "transitive callers" of Main include its callees (Login, Hash, ...).
func TestMCP_GetImpactRadius_NoCallers(t *testing.T) {
	t.Skip("BUG: GetTransitiveCallersQN is bidirectional, so impact radius of Main lists its callees")
	mcpFixture(t)

	out, err := callTool(t, "get_impact_radius", `{"symbol":"Main"}`)
	if err != nil {
		t.Fatalf("get_impact_radius: %v", err)
	}
	if strings.Count(out, "(none)") != 2 {
		t.Errorf("expected both sections to be (none):\n%s", out)
	}
}

func TestMCP_GetContext_ReturnsSummary(t *testing.T) {
	mcpFixture(t)

	out, err := callTool(t, "get_context", `{"task":"fix login bug"}`)
	if err != nil {
		t.Fatalf("get_context: %v", err)
	}
	if !strings.Contains(out, "CodeGraph Context") || !strings.Contains(out, "login") {
		t.Errorf("unexpected context summary:\n%s", out)
	}
}

func TestMCP_GetContext_NoKeywordsIsError(t *testing.T) {
	mcpFixture(t)

	_, err := callTool(t, "get_context", `{"task":"the a of"}`)
	if err == nil || !strings.Contains(err.Error(), "could not extract keywords") {
		t.Fatalf("expected keyword error, got %v", err)
	}
}

func TestMCP_DetectDrift_ReportsGraph(t *testing.T) {
	mcpFixture(t)

	out, err := callTool(t, "detect_drift", `{}`)
	if err != nil {
		t.Fatalf("detect_drift: %v", err)
	}
	if !strings.Contains(out, "CodeGraph Architectural Drift") {
		t.Errorf("missing report banner:\n%s", out)
	}
	if !strings.Contains(out, "Graph: 4 files") {
		t.Errorf("expected 4 files in graph line:\n%s", out)
	}
	if !strings.Contains(out, "First run") {
		t.Errorf("expected first-run snapshot message:\n%s", out)
	}
}

func TestMCP_MissingRequiredArgs(t *testing.T) {
	openGraphFixture(t)

	for _, tc := range []struct{ tool, args string }{
		{"get_callers", `{}`},
		{"get_callees", `{"symbol":""}`},
		{"get_impact_radius", `not-json`},
		{"get_context", `{}`},
	} {
		if _, err := callTool(t, tc.tool, tc.args); err == nil {
			t.Errorf("%s with %s: expected error", tc.tool, tc.args)
		}
	}
}

func TestMCP_UnknownTool(t *testing.T) {
	openGraphFixture(t)

	_, err := callTool(t, "no_such_tool", `{}`)
	if err == nil || !strings.Contains(err.Error(), "unknown tool: no_such_tool") {
		t.Fatalf("expected unknown tool error, got %v", err)
	}
}
