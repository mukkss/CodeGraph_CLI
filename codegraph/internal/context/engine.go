package context

import (
	"fmt"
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
}

// ContextResult is the final AI-ready context payload
type ContextResult struct {
	Task          string
	Keywords      []string
	RelevantFiles []FileContext
	CallGraph     []string
	Summary       string
}

// tokenize breaks a task description into lowercase keywords, removing stop words.
func tokenize(task string) []string {
	stopWords := map[string]bool{
		"a": true, "an": true, "the": true, "is": true, "in": true,
		"on": true, "at": true, "to": true, "for": true, "of": true,
		"and": true, "or": true, "but": true, "not": true, "with": true,
		"this": true, "fix": true, "bug": true, "issue": true, "add": true,
		"i": true, "we": true, "it": true, "do": true, "how": true,
		"from": true, "that": true, "be": true, "as": true,
	}

	// Split on non-alphanumeric characters
	words := strings.FieldsFunc(strings.ToLower(task), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})

	seen := map[string]bool{}
	var keywords []string
	for _, w := range words {
		if len(w) >= 3 && !stopWords[w] && !seen[w] {
			keywords = append(keywords, w)
			seen[w] = true
		}
	}
	return keywords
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
func Generate(task string) (*ContextResult, error) {
	keywords := tokenize(task)
	if len(keywords) == 0 {
		return nil, fmt.Errorf("could not extract keywords from task: %q", task)
	}

	// --- Step 1: Score all symbols ---
	allSymbols, err := store.ListSymbols()
	if err != nil {
		return nil, fmt.Errorf("failed to load symbols: %w", err)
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
	for _, s := range allSymbols {
		sc := scoreSymbol(s.Name, s.Kind, s.Path, keywords)
		if sc > 0 {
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
	}

	// --- Step 2: Group matches by file, keep top symbols ---
	const maxSymbolsPerFile = 10
	const maxFiles = 8
	const minScore = 2

	fileMap := map[string][]scoredSymbol{}
	for _, s := range scored {
		if s.Score >= minScore {
			fileMap[s.Path] = append(fileMap[s.Path], s)
		}
	}

	// Sort files by aggregate score descending
	type fileSummary struct {
		path     string
		score    int
		symbols  []scoredSymbol
	}

	var files []fileSummary
	for path, syms := range fileMap {
		total := 0
		for _, s := range syms {
			total += s.Score
		}
		// sort symbols within file by score desc (simple insertion)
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

	// Sort files by score desc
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

	for _, f := range files {
		for i, s := range f.symbols {
			if i > 2 {
				break // Only expand call graph for top 3 symbols per file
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

	// Cap call graph size
	const maxEdges = 30
	if len(callGraph) > maxEdges {
		callGraph = callGraph[:maxEdges]
	}

	// --- Step 4: Build language map for file listing ---
	allFiles, _ := store.ListFiles()
	langMap := map[string]string{}
	for _, f := range allFiles {
		langMap[f.Path] = f.Language
	}

	// --- Step 5: Assemble result ---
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
		relevantFiles = append(relevantFiles, FileContext{
			Path:     f.path,
			Language: langMap[f.path],
			Symbols:  syms,
		})
	}

	result := &ContextResult{
		Task:          task,
		Keywords:      keywords,
		RelevantFiles: relevantFiles,
		CallGraph:     callGraph,
	}
	result.Summary = buildSummary(result)
	return result, nil
}

// buildSummary formats the ContextResult as a compact, AI-readable text block.
func buildSummary(r *ContextResult) string {
	var sb strings.Builder

	sb.WriteString("=== CodeGraph Context ===\n")
	sb.WriteString(fmt.Sprintf("Task:     %s\n", r.Task))
	sb.WriteString(fmt.Sprintf("Keywords: %s\n", strings.Join(r.Keywords, ", ")))
	sb.WriteString(fmt.Sprintf("Files:    %d relevant\n\n", len(r.RelevantFiles)))

	if len(r.RelevantFiles) == 0 {
		sb.WriteString("No relevant symbols found. Run 'codegraph build' first or broaden your task description.\n")
		return sb.String()
	}

	sb.WriteString("--- Relevant Symbols ---\n")
	for _, f := range r.RelevantFiles {
		sb.WriteString(fmt.Sprintf("\n%s  [%s]\n", f.Path, f.Language))
		for _, s := range f.Symbols {
			loc := fmt.Sprintf("L%d", s.Line)
			if s.EndLine > 0 && s.EndLine != s.StartLine {
				loc = fmt.Sprintf("L%d–%d", s.StartLine, s.EndLine)
			}
			sb.WriteString(fmt.Sprintf("  %-10s %-25s %s\n", s.Kind, s.Name, loc))
		}
	}

	if len(r.CallGraph) > 0 {
		sb.WriteString("\n--- Call Graph (relevant edges) ---\n")
		for _, e := range r.CallGraph {
			sb.WriteString(fmt.Sprintf("  %s\n", e))
		}
	}

	sb.WriteString("\n=========================\n")
	return sb.String()
}
