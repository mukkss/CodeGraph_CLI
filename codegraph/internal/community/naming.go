package community

import (
	"path/filepath"
	"sort"
	"strings"
)

// NameCommunity generates a human-readable name for a cluster of symbols.
//
// Heuristics:
// 1. Dominant File: If >50% of symbols come from one file, name after that file.
// 2. Dominant Class: If one class provides a large share, name after the class.
// 3. Keyword Fallback: Use the top 2-3 most frequent unique words in the community.
func NameCommunity(nodes []string) string {
	if len(nodes) == 0 {
		return "empty-module"
	}

	fileCounts := make(map[string]int)
	symbolCounts := make(map[string]int)
	wordCounts := make(map[string]int)

	for _, qn := range nodes {
		// Split QN: path/to/file.go::SymbolName
		parts := strings.Split(qn, "::")
		filePath := parts[0]
		symName := ""
		if len(parts) > 1 {
			symName = parts[1]
		}

		// 1. File Count
		baseFile := filepath.Base(filePath)
		ext := filepath.Ext(baseFile)
		nameWithoutExt := strings.TrimSuffix(baseFile, ext)
		fileCounts[nameWithoutExt]++

		// 2. Symbol Count (if it's a class/struct/type)
		if symName != "" {
			symbolCounts[symName]++

			// 3. Keyword Extraction
			words := tokenize(symName)
			for _, w := range words {
				wordCounts[strings.ToLower(w)]++
			}
		}
	}

	// Heuristic 1: Dominant File (>50%)
	total := len(nodes)
	for _, file := range sortedKeys(fileCounts) {
		if float64(fileCounts[file])/float64(total) > 0.5 {
			return file + "-module"
		}
	}

	// Heuristic 2: Dominant Class. Only meaningful for communities of at least
	// four members; in smaller ones a single symbol is trivially a large share.
	// Ties on count are broken by name so the result is deterministic.
	if total >= 4 {
		bestSym, bestCount := "", 0
		for _, sym := range sortedKeys(symbolCounts) {
			if c := symbolCounts[sym]; c > bestCount {
				bestSym, bestCount = sym, c
			}
		}
		if bestSym != "" && float64(bestCount)/float64(total) > 0.3 && len(bestSym) > 3 {
			return strings.ToLower(bestSym) + "-engine"
		}
	}

	// Heuristic 3: Top Keywords
	type kv struct {
		k string
		v int
	}
	var ss []kv
	for _, k := range sortedKeys(wordCounts) {
		if len(k) < 3 { // skip short words
			continue
		}
		ss = append(ss, kv{k, wordCounts[k]})
	}
	// Sort by count descending, then keyword ascending, so ties are stable.
	sort.SliceStable(ss, func(i, j int) bool {
		if ss[i].v != ss[j].v {
			return ss[i].v > ss[j].v
		}
		return ss[i].k < ss[j].k
	})

	if len(ss) >= 2 {
		return ss[0].k + "-" + ss[1].k
	} else if len(ss) == 1 {
		return ss[0].k + "-service"
	}

	return "shared-utility"
}

// sortedKeys returns the keys of m in ascending order.
func sortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// tokenize splits camelCase or snake_case names into words.
func tokenize(s string) []string {
	var words []string
	var current strings.Builder

	for i, r := range s {
		if i > 0 && ((r >= 'A' && r <= 'Z') || r == '_' || r == '-') {
			if current.Len() > 0 {
				words = append(words, current.String())
				current.Reset()
			}
			if r == '_' || r == '-' {
				continue
			}
		}
		current.WriteRune(r)
	}
	if current.Len() > 0 {
		words = append(words, current.String())
	}
	return words
}
