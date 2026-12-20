package context

import (
	"fmt"
	"os"
	"strings"
	"unicode"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

// SymbolMatch holds a symbol relevant to the task
type SymbolMatch struct {
	Name      string
	Kind      string
	Path      string
	Line      int
	StartLine int
	EndLine   int
	Score     int
}

// FileContext summarizes a relevant file
type FileContext struct {
	Path     string
	Language string
	Symbols  []SymbolMatch
	Imports  []string
}

// ContextResult is the final AI-ready context payload
type ContextResult struct {
	Task          string
	Keywords      []string
	RelevantFiles []FileContext
	CallGraph     []string
	Summary       string
}

// synonyms maps common developer intent words to related terms.
// Expanded as a data problem — add new entries based on failed evaluation queries.
var synonyms = map[string][]string{
	"auth":     {"login", "session", "token", "authenticate"},
	"login":    {"auth", "session", "authenticate"},
	"error":    {"exception", "failure", "panic", "fault"},
	"request":  {"query", "call", "fetch", "http"},
	"database": {"db", "store", "repository", "dao"},
	"route":    {"handler", "endpoint", "path", "mux"},
	"render":   {"template", "view", "output", "write"},
	"parse":    {"decode", "unmarshal", "read", "scan"},
}

// tokenize breaks a task description into lowercase keywords, expanding
// camelCase, removing stop words, and adding synonym expansions.
func tokenize(task string) []string {
	stopWords := map[string]bool{
		"a": true, "an": true, "the": true, "is": true, "in": true,
		"on": true, "at": true, "to": true, "for": true, "of": true,
		"and": true, "or": true, "but": true, "not": true, "with": true,
		"this": true, "fix": true, "bug": true, "issue": true, "add": true,
		"i": true, "we": true, "it": true, "do": true, "how": true,
		"from": true, "that": true, "be": true, "as": true,
	}

	// Expand camelCase before splitting.
	expanded := expandCamelCase(task)

	words := strings.FieldsFunc(strings.ToLower(expanded), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})

	seen := map[string]bool{}
	var keywords []string
	for _, w := range words {
		if len(w) >= 3 && !stopWords[w] && !seen[w] {
			keywords = append(keywords, w)
			seen[w] = true
			// Expand synonyms for this word.
			for _, syn := range synonyms[w] {
				if !seen[syn] {
					keywords = append(keywords, syn)
					seen[syn] = true
				}
			}
		}
	}
	return keywords
}

// expandCamelCase inserts a space before each uppercase letter that follows a
// lowercase letter, splitting camelCase into separate words.
func expandCamelCase(s string) string {
	var b strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		if i > 0 && unicode.IsUpper(r) && unicode.IsLower(runes[i-1]) {
			b.WriteRune(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// scoreSymbol returns a match score for a symbol against the keyword list.
// Higher = more relevant.
func scoreSymbol(name, kind, path string, keywords []string) int {
	nameLower := strings.ToLower(name)
	pathLower := strings.ToLower(path)
	score := 0

	for _, kw := range keywords {
		if nameLower == kw {
			score += 10 // exact match
		} else if strings.HasPrefix(nameLower, kw) || strings.HasSuffix(nameLower, kw) {
			score += 6
		} else if strings.Contains(nameLower, kw) {
			score += 4
		}
		if strings.Contains(pathLower, kw) {
			score += 2
		}
	}

	// Slight boost for functions/methods over types
	if kind == "function" || kind == "method" {
		score += 1
	}

	return score
}

// Generate produces an AI-ready context for a given task description.
// detailLevel can be "raw", "light", "full", or "auto".
func Generate(task string, detailLevel string) (*ContextResult, error) {
	if detailLevel == "" {
		detailLevel = "auto"
	}

	keywords := tokenize(task)
	if len(keywords) == 0 {
		return nil, fmt.Errorf("could not extract keywords from task: %q", task)
	}

	// --- Step 1: Score all symbols ---
	// Use the high-performance FTS5 Search engine
	searchResults, err := store.SearchSymbols(task, 50)
	if err != nil {
		return nil, fmt.Errorf("failed to search symbols: %w", err)
	}

	type scoredSymbol struct {
		Name      string
		Kind      string
		Path      string
		Line      int
		StartLine int
		EndLine   int
		Score     int
	}

	var scored []scoredSymbol
	for i, s := range searchResults {
		// Assign a pseudo-score based on rank to keep the downstream grouping logic intact
		sc := 100 - i
		if sc < 1 {
			sc = 1
		}
		scored = append(scored, scoredSymbol{
			Name:      s.Name,
			Kind:      s.Kind,
			Path:      s.Path,
			Line:      s.Line,
			StartLine: s.StartLine,
			EndLine:   s.EndLine,
			Score:     sc,
		})
	}

	// --- Step 2: Group matches by file, keep top symbols ---
	const maxSymbolsPerFile = 5
	const maxFiles = 5
	const minScore = 2

	fileMap := map[string][]scoredSymbol{}
	for _, s := range scored {
		if s.Score >= minScore {
			fileMap[s.Path] = append(fileMap[s.Path], s)
		}
	}

	type fileSummary struct {
		path    string
		score   int
		symbols []scoredSymbol
	}

	var files []fileSummary
	for path, syms := range fileMap {
		total := 0
		for _, s := range syms {
			total += s.Score
		}
		for i := 1; i < len(syms); i++ {
			for j := i; j > 0 && syms[j].Score > syms[j-1].Score; j-- {
				syms[j], syms[j-1] = syms[j-1], syms[j]
			}
		}
		if len(syms) > maxSymbolsPerFile {
			syms = syms[:maxSymbolsPerFile]
		}
		files = append(files, fileSummary{path: path, score: total, symbols: syms})
	}

	for i := 1; i < len(files); i++ {
		for j := i; j > 0 && files[j].score > files[j-1].score; j-- {
			files[j], files[j-1] = files[j-1], files[j]
		}
	}
	if len(files) > maxFiles {
		files = files[:maxFiles]
	}

	// --- Step 3: Build call graph for top symbols ---
	var callGraph []string
	seen := map[string]bool{}

	if detailLevel == "full" || detailLevel == "auto" {
		for _, f := range files {
			for i, s := range f.symbols {
				if i > 2 {
					break
				}
				callers, _ := store.GetCallers(s.Name)
				for _, c := range callers {
					edge := fmt.Sprintf("%s → %s", c, s.Name)
					if !seen[edge] {
						callGraph = append(callGraph, edge)
						seen[edge] = true
					}
				}
				callees, _ := store.GetCallees(s.Name)
				for _, c := range callees {
					edge := fmt.Sprintf("%s → %s", s.Name, c)
					if !seen[edge] {
						callGraph = append(callGraph, edge)
						seen[edge] = true
					}
				}
			}
		}
	}

	const maxEdges = 30
	if len(callGraph) > maxEdges {
		callGraph = callGraph[:maxEdges]
	}

	// --- Step 4: Build language map ---
	allFiles, _ := store.ListFiles()
	langMap := map[string]string{}
	for _, f := range allFiles {
		langMap[f.Path] = f.Language
	}

	var relevantFiles []FileContext
	for _, f := range files {
		var syms []SymbolMatch
		for _, s := range f.symbols {
			syms = append(syms, SymbolMatch{
				Name:      s.Name,
				Kind:      s.Kind,
				Path:      s.Path,
				Line:      s.Line,
				StartLine: s.StartLine,
				EndLine:   s.EndLine,
				Score:     s.Score,
			})
		}
		deps, _ := store.GetFileDependencies(f.path)

		relevantFiles = append(relevantFiles, FileContext{
			Path:     f.path,
			Language: langMap[f.path],
			Symbols:  syms,
			Imports:  deps,
		})
	}

	result := &ContextResult{
		Task:          task,
		Keywords:      keywords,
		RelevantFiles: relevantFiles,
		CallGraph:     callGraph,
	}
	result.Summary = buildSummary(result, detailLevel)
	return result, nil
}

func buildSummary(r *ContextResult, detailLevel string) string {
	if len(r.RelevantFiles) == 0 {
		return "No relevant context found. Run 'codegraph build' first or broaden your task description.\n"
	}

	// If explicitly raw, strip ALL boilerplate and just return file contents.
	if detailLevel == "raw" {
		var sb strings.Builder
		for _, f := range r.RelevantFiles {
			rawContent, readErr := os.ReadFile(f.Path)
			if readErr == nil {
				sb.WriteString(fmt.Sprintf("// %s\n", f.Path))
				sb.WriteString(stripBoilerplate(string(rawContent)))
				sb.WriteString("\n\n")
			}
		}
		return sb.String()
	}

	var sb strings.Builder

	// Only add boilerplate for full graph requests. Light shouldn't have much.
	if detailLevel == "full" || detailLevel == "auto" {
		sb.WriteString(fmt.Sprintf("=== CodeGraph Context ===\nTask:     %s\nKeywords: %s\nFiles:    %d relevant\n\n",
			r.Task, strings.Join(r.Keywords, ", "), len(r.RelevantFiles)))
	}

	for _, f := range r.RelevantFiles {
		rawContent, readErr := os.ReadFile(f.Path)
		rawTokens := 0
		if readErr == nil {
			rawTokens = len(rawContent) / 4 // rough estimate
		}

		level := detailLevel
		if level == "auto" {
			if rawTokens < 200 && readErr == nil {
				level = "raw"
			} else if rawTokens < 800 {
				level = "light"
			} else {
				level = "full"
			}
		}

		if level == "raw" && readErr == nil {
			sb.WriteString(fmt.Sprintf("// %s\n", f.Path))
			sb.WriteString(stripBoilerplate(string(rawContent)))
			sb.WriteString("\n\n")
		} else if level == "light" {
			sb.WriteString(fmt.Sprintf("File: %s\n", f.Path))

			if len(f.Imports) > 0 {
				sb.WriteString("  Deps: ")
				for i, imp := range f.Imports {
					if i >= 10 {
						sb.WriteString("...")
						break
					}
					if i > 0 {
						sb.WriteString(", ")
					}
					sb.WriteString(imp)
				}
				sb.WriteString("\n")
			}

			// signatures only
			for _, s := range f.Symbols {
				if isStandardSymbol(s.Name) {
					continue
				}
				sb.WriteString(fmt.Sprintf("  %s %s(...)\n", s.Kind, s.Name))
			}
			sb.WriteString("\n")
		} else {
			sb.WriteString(fmt.Sprintf("File: %s (summary)\n", f.Path))

			if len(f.Imports) > 0 {
				sb.WriteString("  Deps: ")
				for i, imp := range f.Imports {
					if i >= 10 {
						sb.WriteString("...")
						break
					}
					if i > 0 {
						sb.WriteString(", ")
					}
					sb.WriteString(imp)
				}
				sb.WriteString("\n")
			}

			// Extract source ONLY for the top-scoring symbol, signatures for the rest
			for i, s := range f.Symbols {
				if i == 0 && s.StartLine > 0 && s.EndLine >= s.StartLine && readErr == nil {
					// Top symbol: extract source but cap it at 30 lines
					sb.WriteString(fmt.Sprintf("  // %s (%s):\n", s.Name, s.Kind))
					maxLines := 30
					end := s.EndLine
					if end-s.StartLine > maxLines {
						end = s.StartLine + maxLines
					}
					extracted := extractLines(string(rawContent), s.StartLine, end)
					sb.WriteString(extracted)
				} else {
					// Secondary symbols: signatures only (skip standard ones)
					if isStandardSymbol(s.Name) {
						continue
					}
					sb.WriteString(fmt.Sprintf("  %s %s(...)\n", s.Kind, s.Name))
				}
			}
			sb.WriteString("\n")
		}
	}

	if (detailLevel == "full" || detailLevel == "auto") && len(r.CallGraph) > 0 {
		sb.WriteString("\n--- Call Graph (relevant edges) ---\n")
		for _, e := range r.CallGraph {
			sb.WriteString(fmt.Sprintf("  %s\n", e))
		}
		sb.WriteString("=========================\n")
	}

	return strings.TrimSpace(sb.String()) + "\n"
}

// stripBoilerplate removes common file boilerplate to save tokens in "raw" mode.
func stripBoilerplate(content string) string {
	lines := strings.Split(content, "\n")
	var out []string

	inImport := false
	inHeader := true // Assume we start in a header

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Strip license/copyright headers at the top
		if inHeader {
			if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") || strings.HasPrefix(trimmed, "*") {
				continue
			}
			if trimmed == "" {
				continue
			}
			inHeader = false // First real code line
		}

		// Strip empty lines and all-comment lines
		if trimmed == "" || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") {
			continue
		}

		// Strip Go import blocks
		if strings.HasPrefix(trimmed, "import (") {
			inImport = true
			continue
		}
		if inImport {
			if strings.HasPrefix(trimmed, ")") {
				inImport = false
			}
			continue
		}
		if strings.HasPrefix(trimmed, "import ") {
			continue
		}

		// Strip Python imports
		if strings.HasPrefix(trimmed, "import ") || (strings.HasPrefix(trimmed, "from ") && strings.Contains(trimmed, " import ")) {
			continue
		}

		out = append(out, line)
	}

	return strings.Join(out, "\n")
}

func isStandardSymbol(name string) bool {
	standards := map[string]bool{
		"__init__": true, "__str__": true, "__repr__": true,
		"Get": true, "Set": true, "get": true, "set": true,
	}
	return standards[name]
}

func extractLines(content string, startLine, endLine int) string {
	lines := strings.Split(content, "\n")
	if startLine < 1 {
		startLine = 1
	}
	if endLine > len(lines) {
		endLine = len(lines)
	}
	if startLine > endLine {
		return ""
	}

	// Add an indentation to the extracted block
	var sb strings.Builder
	for i := startLine - 1; i < endLine; i++ {
		sb.WriteString("    " + lines[i] + "\n")
	}
	return sb.String()
}
