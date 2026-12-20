// Generated from real CLI runs against a scratch copy of this repository.
// Output is copied verbatim (ANSI codes stripped). "truncated" counts lines omitted from the display.

export type ShowcaseItem = {
  id: string;
  command: string;
  note: string;
  text: string;
  truncated: number;
};

export const showcase: ShowcaseItem[] = [
  {
    "id": "trace",
    "command": "codegraph trace Parse",
    "note": "",
    "text": "Callers of Parse (18)\n────────────────────────────────────────\n\nDepth 1:\n  - TestWorkflowTokens\n  - TestFlowCompleteness\n  - TestImpactAccuracy\n  - TestSearchQuality\n  - TestBenchmarkGraph\n  - TestTokenEfficiency\n  - TestPerformance\n  - runBuildEngine\n  - WriteHTML\n  - TestAdapterRegistry_RegisterAllWiresEngine\n  - TestAdapterBaseWalk_MaxDepthLimitsSymbols\n  - TestAdapterGo_BUG_MaxDepthIgnored\n  - parseFixture\n  - TestParser_TopLevelCallsDropped\n  - TestParser_EmptySource\n  - TestParser_UnsupportedLanguage\n  - TestCrossLanguageConsistency\n  - TestParser_BUG_GoGroupedTypeDecl",
    "truncated": 0
  },
  {
    "id": "path",
    "command": "codegraph path runBuildEngine Parse",
    "note": "",
    "text": "Path from runBuildEngine to Parse (1 hop(s))\n  1. runBuildEngine  (codegraph/cmd/build.go:29)\n  2. Parse  (codegraph/internal/parser/engine.go:72)",
    "truncated": 0
  },
  {
    "id": "audit",
    "command": "codegraph audit --diff HEAD~1",
    "note": "Run on a scratch copy of this repository, comparing against the previous commit.",
    "text": "Diff impact vs HEAD~1\n────────────────────────────────────────\n\nChanged files (4):\n  - README.md\n  - codegraph/internal/scanner/scanner.go\n  - codegraph/internal/watch/watch.go\n  - codegraph/tests/unit/language_names_test.go\n\nChanged symbols (19):\n  - function Scan (codegraph/internal/scanner/scanner.go:18)\n  - function ValidLanguages (codegraph/internal/scanner/scanner.go:119)\n  - function ResolveLanguages (codegraph/internal/scanner/scanner.go:137)\n  - function Extensions (codegraph/internal/scanner/scanner.go:165)\n  - function detectLanguage (codegraph/internal/scanner/scanner.go:173)\n  - function fileHash (codegraph/internal/scanner/scanner.go:177)\n  - struct Config (codegraph/internal/watch/watch.go:23)\n  - function SupportedExtensions (codegraph/internal/watch/watch.go:44)\n  - function ExtensionsFor (codegraph/internal/watch/watch.go:57)\n  - function IsIgnored (codegraph/internal/watch/watch.go:72)\n  - function WatchDirs (codegraph/internal/watch/watch.go:87)\n  - function Run (codegraph/internal/watch/watch.go:106)\n  - function relevant (codegraph/internal/watch/watch.go:180)\n  - function buildLoop (codegraph/internal/watch/watch.go:209)\n  - function scanWithLanguages (codegraph/tests/unit/language_names_test.go:14)\n  - function TestLanguageNames_CaseTrimAndAliases (codegraph/tests/unit/language_names_test.go:38)\n  - function TestLanguageNames_UnknownWarnsAndIndexesNothing (codegraph/tests/unit/language_names_test.go:58)\n  - function TestLanguageNames_EmptyListIndexesAll (codegraph/tests/unit/language_names_test.go:74)\n  - function TestLanguageNames_WatchAndScannerAgree (codegraph/tests/unit/language_names_test.go:84)\n",
    "truncated": 19
  },
  {
    "id": "deadcode",
    "command": "codegraph deadcode",
    "note": "",
    "text": "Found 34 unreferenced symbol(s) in 17 file(s):\n\ncodegraph/cmd/audit.go\n  L95    function   runDiffAudit\n\ncodegraph/cmd/build.go\n  L29    function   runBuildEngine\n  L85    struct     result\n  L229   function   runEmbedPipeline\n\ncodegraph/cmd/init.go\n  L16    function   ok\n  L17    function   skip\n  L126   function   ensureGitignore\n\ncodegraph/cmd/path.go\n  L53    struct     hop\n\ncodegraph/cmd/search.go\n  L40    function   runSearchCmd\n\ncodegraph/cmd/serve.go\n  L57    function   runWatcher\n  L89    function   rebuildGraph\n",
    "truncated": 44
  },
  {
    "id": "context",
    "command": "codegraph context \"fix login bug\"",
    "note": "",
    "text": "=== CodeGraph Context ===\nTask:     fix login bug\nKeywords: login, auth, session, authenticate\nFiles:    3 relevant\n\nFile: codegraph/tests/unit/parser_test.go (summary)\n  Deps: Background, Contains, ContainsAny, Error, Errorf, Fatal, Fatalf, Helper, Join, ReadFile...\n  // TestParser_BUG_GoGroupedTypeDecl (function):\n    func TestParser_BUG_GoGroupedTypeDecl(t *testing.T) {\n\n    \tengine := newTestEngine()\n    \tsrc := []byte(\"package p\\ntype (\\n\\tA struct{}\\n\\tB int\\n)\\n\")\n    \tsymbols, _, err := engine.Parse(context.Background(), \"go\", \"p.go\", src)\n    \tif err != nil {\n    \t\tt.Fatalf(\"parse: %v\", err)\n    \t}\n    \tgot := symbolSet(symbols)\n    \twant := []string{\"A:struct\", \"B:struct\"}\n    \tif strings.Join(got, \",\") != strings.Join(want, \",\") {\n    \t\tt.Errorf(\"got %v want %v\", got, want)\n    \t}\n    }\n  function TestParser_BUG_CCallerNames(...)\n  function TestParser_BUG_PythonMethodParentName(...)\n  function TestParser_BUG_RustMethodCalleeReceiver(...)\n  function TestParser_BUG_TypeScriptInterfaceMissing(...)\n\nFile: codegraph/tests/unit/scanner_test.go (summary)\n  Deps: Chdir, Cleanup, Dir, Error, Errorf, Fatal, Fatalf, Getwd, Helper, Join...\n  // TestScanner_BUG_IgnoredRootName (function):",
    "truncated": 61
  }
];
