package unit

import (
	"sort"
	"strings"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/security"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/mukkss/CodeGraph_CLI/codegraph/tests/testutil"
)

// setupSecurityGraph points the project config and the store at a fresh temp
// database, then inserts the given symbols (one file) and call edges.
func setupSecurityGraph(t *testing.T, symbols []string, edges [][2]string) {
	t.Helper()
	chdirTemp(t)
	dbPath := testutil.TempDB(t)

	writeConfig(t, "db_path: '"+dbPath+"'\n"+
		"ignore: []\n"+
		"security:\n"+
		"  sensitive_patterns: [password, secret, db]\n"+
		"  auth_patterns: [auth, login, validate]\n")

	store.Reset()
	t.Cleanup(store.Reset)

	if err := store.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	if err := store.UpsertFile("api.go", "go", "hash"); err != nil {
		t.Fatalf("UpsertFile: %v", err)
	}
	for i, name := range symbols {
		if err := store.InsertSymbol("api.go", name, "function", i+1, i+1, 0, i+1, 0, name, ""); err != nil {
			t.Fatalf("InsertSymbol %s: %v", name, err)
		}
	}
	for _, e := range edges {
		if err := store.InsertCallEdge(e[0], e[1]); err != nil {
			t.Fatalf("InsertCallEdge %v: %v", e, err)
		}
	}
}

// pathStrings renders each vulnerability's path as "a > b > c", sorted.
func pathStrings(vulns []security.Vulnerability) []string {
	var out []string
	for _, v := range vulns {
		out = append(out, strings.Join(v.Path, " > "))
	}
	sort.Strings(out)
	return out
}

func TestSecurity_NoSensitiveSymbols(t *testing.T) {
	setupSecurityGraph(t, []string{"Handler", "Helper"}, [][2]string{{"Handler", "Helper"}})

	report, err := security.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if report.TotalSensitive != 0 || len(report.Vulnerabilities) != 0 {
		t.Errorf("expected clean report, got sensitive=%d vulns=%d", report.TotalSensitive, len(report.Vulnerabilities))
	}
}

func TestSecurity_UnprotectedEntryPoint(t *testing.T) {
	setupSecurityGraph(t, []string{"HandleRequest", "GetPassword"}, [][2]string{{"HandleRequest", "GetPassword"}})

	report, err := security.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if report.TotalSensitive != 1 || report.TotalAuth != 0 {
		t.Errorf("counts: sensitive=%d auth=%d, want 1/0", report.TotalSensitive, report.TotalAuth)
	}
	if len(report.Vulnerabilities) != 1 {
		t.Fatalf("expected 1 vulnerability, got %d: %+v", len(report.Vulnerabilities), report.Vulnerabilities)
	}
	v := report.Vulnerabilities[0]
	if v.Type != "Unprotected Entry Point" {
		t.Errorf("Type = %q", v.Type)
	}
	if v.Target != "GetPassword" {
		t.Errorf("Target = %q", v.Target)
	}
	if strings.Join(v.Path, ">") != "HandleRequest>GetPassword" {
		t.Errorf("Path = %v, want [HandleRequest GetPassword]", v.Path)
	}
}

func TestSecurity_AuthCallerProtects(t *testing.T) {
	setupSecurityGraph(t,
		[]string{"HandleRequest", "ValidateSession", "GetPassword"},
		[][2]string{{"HandleRequest", "ValidateSession"}, {"ValidateSession", "GetPassword"}})

	report, err := security.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if report.TotalAuth != 1 {
		t.Errorf("TotalAuth = %d, want 1", report.TotalAuth)
	}
	if len(report.Vulnerabilities) != 0 {
		t.Errorf("expected auth-protected path to be clean, got %+v", report.Vulnerabilities)
	}
}

func TestSecurity_AuthTargetIsNotReported(t *testing.T) {
	// "ValidateSecret" matches both a sensitive and an auth pattern; being an
	// auth node means it is treated as protected at the source.
	setupSecurityGraph(t, []string{"Handler", "ValidateSecret"}, [][2]string{{"Handler", "ValidateSecret"}})

	report, err := security.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if report.TotalSensitive != 1 {
		t.Errorf("TotalSensitive = %d, want 1", report.TotalSensitive)
	}
	if len(report.Vulnerabilities) != 0 {
		t.Errorf("expected no vulnerabilities, got %+v", report.Vulnerabilities)
	}
}

func TestSecurity_MultipleEntryPoints(t *testing.T) {
	setupSecurityGraph(t,
		[]string{"EntryA", "EntryB", "GetPassword"},
		[][2]string{{"EntryA", "GetPassword"}, {"EntryB", "GetPassword"}})

	report, err := security.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	got := pathStrings(report.Vulnerabilities)
	want := []string{"EntryA > GetPassword", "EntryB > GetPassword"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("paths = %v, want %v", got, want)
	}
}

func TestSecurity_PathThroughUnprotectedIntermediate(t *testing.T) {
	setupSecurityGraph(t,
		[]string{"Entry", "Service", "GetPassword"},
		[][2]string{{"Entry", "Service"}, {"Service", "GetPassword"}})

	report, err := security.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	got := pathStrings(report.Vulnerabilities)
	if len(got) != 1 || got[0] != "Entry > Service > GetPassword" {
		t.Errorf("paths = %v, want [Entry > Service > GetPassword]", got)
	}
}

func TestSecurity_OnlyOpenRootReported(t *testing.T) {
	// Auth guards one route to the target; the other route is open.
	setupSecurityGraph(t,
		[]string{"Guarded", "Login", "Open", "GetPassword"},
		[][2]string{{"Guarded", "Login"}, {"Login", "GetPassword"}, {"Open", "GetPassword"}})

	report, err := security.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	got := pathStrings(report.Vulnerabilities)
	if len(got) != 1 || got[0] != "Open > GetPassword" {
		t.Errorf("paths = %v, want [Open > GetPassword]", got)
	}
}

func TestSecurity_SensitiveMatchIsCaseInsensitiveSubstring(t *testing.T) {
	setupSecurityGraph(t, []string{"dbConnectionPool", "UserPASSWORDHash", "Unrelated"}, nil)

	report, err := security.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if report.TotalSensitive != 2 {
		t.Errorf("TotalSensitive = %d, want 2", report.TotalSensitive)
	}
}

func TestSecurity_IsolatedSensitiveSymbolIsItsOwnEntryPoint(t *testing.T) {
	setupSecurityGraph(t, []string{"GetPassword"}, nil)

	report, err := security.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	got := pathStrings(report.Vulnerabilities)
	if len(got) != 1 || got[0] != "GetPassword" {
		t.Errorf("paths = %v, want [GetPassword]", got)
	}
}

func TestSecurity_RenderReport(t *testing.T) {
	clean := security.RenderReport(&security.ScanReport{TotalSensitive: 2, TotalAuth: 1})
	if !strings.Contains(clean, "No unprotected sensitive paths detected") {
		t.Errorf("clean report missing success line:\n%s", clean)
	}
	if !strings.Contains(clean, "Scanning for paths to 2 sensitive symbols using 1 auth patterns") {
		t.Errorf("clean report missing summary line:\n%s", clean)
	}

	dirty := security.RenderReport(&security.ScanReport{
		Vulnerabilities: []security.Vulnerability{{
			Type:   "Unprotected Entry Point",
			Target: "GetPassword",
			Path:   []string{"HandleRequest", "GetPassword"},
		}},
	})
	for _, want := range []string{"UNPROTECTED PATHS (1 found)", "Target: GetPassword", "HandleRequest → GetPassword", "Found 1 security risks"} {
		if !strings.Contains(dirty, want) {
			t.Errorf("dirty report missing %q:\n%s", want, dirty)
		}
	}
}
