package store

import (
	"math"
	"strings"
	"unicode"
)

// SearchResult represents a ranked symbol match from a keyword search.
type SearchResult struct {
	Symbol
	Score int
}

// SearchSymbols performs keyword-based ranked symbol search.
// It first attempts an FTS5 search (fast, stemmed), then falls back
// to a LIKE-based search if FTS5 is unavailable or returns 0 results.
func SearchSymbols(query string, limit int) ([]Symbol, error) {
	tokens := normalizeQuery(query)
	if len(tokens) == 0 {
		return nil, nil
	}

	// 1. Try FTS5 Search first (porter stemmed, fast)
	results, err := fts5Search(tokens, limit)
	if err == nil && len(results) > 0 {
		// Keep zero-score hits: FTS5 matched them on a porter stem
		// (e.g. "validating" -> "valid"), which the heuristic score cannot see.
		ranked := scoreResults(results, tokens, query, true)
		return limitResults(ranked, limit), nil
	}

	// 2. Fallback to existing LIKE-based search
	candidates, err := fetchCandidates(tokens, limit*5)
	if err != nil {
		return nil, err
	}

	if len(candidates) == 0 {
		// Fallback 2: retry with only the longest token
		best := longestToken(tokens)
		candidates, err = fetchCandidates([]string{best}, limit*5)
		if err != nil {
			return nil, err
		}
	}

	// Score and rank.
	ranked := scoreResults(candidates, tokens, query, false)
	return limitResults(ranked, limit), nil
}

func limitResults(ranked []SearchResult, limit int) []Symbol {
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	out := make([]Symbol, len(ranked))
	for i, r := range ranked {
		out[i] = r.Symbol
	}
	return out
}

// fts5Search queries the virtual FTS5 table using OR matching for tokens.
func fts5Search(tokens []string, limit int) ([]Symbol, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	// Build FTS query: "token1 OR token2"
	ftsQuery := strings.Join(tokens, " OR ")

	query := `
	SELECT s.kind, s.name, f.path, s.line, s.start_line, s.start_col, s.end_line, s.end_col,
	       COALESCE(s.qualified_name, ''), COALESCE(s.parent_name, '')
	FROM symbols_fts ft
	JOIN symbols s ON ft.rowid = s.rowid
	JOIN files f ON f.id = s.file_id
	WHERE symbols_fts MATCH ?
	ORDER BY rank
	LIMIT ?
	`

	rows, err := db.Query(query, ftsQuery, limit*3)
	if err != nil {
		return nil, err // FTS table might not exist
	}
	defer rows.Close()

	var out []Symbol
	for rows.Next() {
		var x Symbol
		rows.Scan(&x.Kind, &x.Name, &x.Path, &x.Line, &x.StartLine, &x.StartCol, &x.EndLine, &x.EndCol,
			&x.QualifiedName, &x.ParentName)
		out = append(out, x)
	}
	return out, nil
}

// normalizeQuery splits a query into lowercase tokens, stripping suffixes.
// It preserves original words while ALSO adding camelCase and snake_case splits.
func normalizeQuery(query string) []string {
	seen := map[string]bool{}
	var tokens []string

	addToken := func(w string) {
		w = stripSuffix(strings.ToLower(w))
		if len(w) >= 2 && !seen[w] {
			tokens = append(tokens, w)
			seen[w] = true
		}
	}

	// Tokenize on non-alphanumeric (but keep underscores to preserve snake_case temporarily)
	words := strings.FieldsFunc(query, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_'
	})

	for _, w := range words {
		// 1. Add the original word (e.g. "FastAPI", "get_user")
		addToken(strings.ReplaceAll(w, "_", ""))

		// 2. Expand camelCase and add parts
		expanded := expandCamelCase(w)
		parts := strings.Fields(expanded)
		if len(parts) > 1 {
			for _, p := range parts {
				addToken(p)
			}
		}

		// 3. Expand snake_case and add parts
		if strings.Contains(w, "_") {
			parts := strings.Split(w, "_")
			for _, p := range parts {
				addToken(p)
			}
		}
	}

	return tokens
}

func stripSuffix(w string) string {
	if len(w) > 5 {
		if strings.HasSuffix(w, "ies") {
			return w[:len(w)-3] + "y" // queries -> query
		}
		if strings.HasSuffix(w, "es") && !strings.HasSuffix(w, "ss") {
			return w[:len(w)-1] // handlers -> handler (rough approximation)
		}
		if strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss") {
			return w[:len(w)-1] // applications -> application
		}
	}
	return w
}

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

func fetchCandidates(tokens []string, limit int) ([]Symbol, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	clauses := make([]string, 0, len(tokens)*2)
	args := make([]interface{}, 0, len(tokens)*2+1)
	for _, tok := range tokens {
		pattern := "%" + tok + "%"
		clauses = append(clauses, "s.name LIKE ?", "f.path LIKE ?")
		args = append(args, pattern, pattern)
	}
	args = append(args, limit)

	query := `
	SELECT s.kind, s.name, f.path, s.line, s.start_line, s.start_col, s.end_line, s.end_col,
	       COALESCE(s.qualified_name, ''), COALESCE(s.parent_name, '')
	FROM symbols s
	JOIN files f ON f.id = s.file_id
	WHERE ` + strings.Join(clauses, " OR ") + `
	LIMIT ?`

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Symbol
	for rows.Next() {
		var x Symbol
		rows.Scan(&x.Kind, &x.Name, &x.Path, &x.Line, &x.StartLine, &x.StartCol, &x.EndLine, &x.EndCol,
			&x.QualifiedName, &x.ParentName)
		out = append(out, x)
	}
	return out, nil
}

// scoreResults applies heuristic ranking (Exact, Prefix, Path, KindBoost, Degree).
// When keepZero is true, candidates with no heuristic score are still returned
// (used for FTS5 hits, which may match only via stemming).
func scoreResults(candidates []Symbol, tokens []string, rawQuery string, keepZero bool) []SearchResult {
	degrees, _ := fetchDegreeMap()

	hasDottedPath := strings.Contains(rawQuery, ".")
	hasPascalCase := isPascalCase(rawQuery)
	hasSnakeCase := isSnakeCase(rawQuery)

	scored := make([]SearchResult, 0, len(candidates))
	for _, c := range candidates {
		nameLower := strings.ToLower(c.Name)
		pathLower := strings.ToLower(c.Path)
		qnLower := strings.ToLower(c.QualifiedName)
		score := 0

		exactMatchFound := false
		for _, tok := range tokens {
			if nameLower == tok {
				score += 100
				exactMatchFound = true
			}
		}

		for _, tok := range tokens {
			if nameLower == tok {
				continue // already counted
			}
			if exactMatchFound && strings.Contains(nameLower, tok) {
				// Don't double count substring tokens if we already matched the exact full name
				continue
			}

			if strings.HasPrefix(nameLower, tok) {
				score += 50
			} else if strings.Contains(nameLower, tok) {
				score += 20
			}

			if strings.Contains(pathLower, tok) {
				score += 10
			}
		}

		// KindBoost Phase 12
		if hasPascalCase && (c.Kind == "class" || c.Kind == "type" || c.Kind == "struct" || c.Kind == "interface") {
			score += 30
		}
		if hasSnakeCase && (c.Kind == "function" || c.Kind == "method") {
			score += 30
		}
		if hasDottedPath && strings.Contains(qnLower, strings.ToLower(rawQuery)) {
			score += 30
		}

		if degree, ok := degrees[c.Name]; ok {
			score += int(math.Min(float64(degree/5*2), 20))
		}

		if score > 0 || keepZero {
			scored = append(scored, SearchResult{Symbol: c, Score: score})
		}
	}

	sortSearchResults(scored)
	return scored
}

func isPascalCase(s string) bool {
	if len(s) == 0 {
		return false
	}
	runes := []rune(s)
	if !unicode.IsUpper(runes[0]) {
		return false
	}
	for i := 1; i < len(runes); i++ {
		if unicode.IsUpper(runes[i]) {
			return true
		}
	}
	return false
}

func isSnakeCase(s string) bool {
	return strings.Contains(s, "_") && strings.ToLower(s) == s
}

func fetchDegreeMap() (map[string]int, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
	SELECT s.name, (
		SELECT COUNT(*) FROM edges WHERE from_symbol = s.id
	) + (
		SELECT COUNT(*) FROM edges WHERE to_symbol = s.id
	) AS degree
	FROM symbols s
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	m := map[string]int{}
	for rows.Next() {
		var name string
		var degree int
		rows.Scan(&name, &degree)
		m[name] = degree
	}
	return m, nil
}

func sortSearchResults(results []SearchResult) {
	n := len(results)
	for i := 1; i < n; i++ {
		for j := i; j > 0; j-- {
			a, b := results[j-1], results[j]
			if shouldSwap(a, b) {
				results[j-1], results[j] = results[j], results[j-1]
			} else {
				break
			}
		}
	}
}

func shouldSwap(a, b SearchResult) bool {
	if a.Score != b.Score {
		return a.Score < b.Score // higher score first
	}
	if len(a.Name) != len(b.Name) {
		return len(a.Name) > len(b.Name) // shorter name first
	}
	depthA := strings.Count(a.Path, "/")
	depthB := strings.Count(b.Path, "/")
	return depthA > depthB // shallower path first
}

func longestToken(tokens []string) string {
	best := ""
	for _, t := range tokens {
		if len(t) > len(best) {
			best = t
		}
	}
	return best
}
