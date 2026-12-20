package unit

import (
	"context"
	"os"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/adapters"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	"github.com/mukkss/CodeGraph_CLI/codegraph/tests/testutil"
)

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

	}

	engine := parser.NewEngine()
	adapters.RegisterAll(engine)

	for _, tt := range tests {
		t.Run(tt.lang, func(t *testing.T) {
			path := testutil.GetFixturePath(t, tt.fixture)
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("failed to read fixture: %v", err)
			}

			symbols, calls, err := engine.Parse(context.Background(), tt.lang, tt.fixture, content)
			if err != nil {
				t.Fatalf("parse failed for %s: %v", tt.lang, err)
			}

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
		t.Errorf("Expected 1+ call. Go: %d, Java: %d", len(goCalls), len(javaCalls) )
	}
}
