package adapters

import "strings"

// NormalizeSymbolName ensures consistent naming across languages
// for graph integrity and semantic search accuracy.
func NormalizeSymbolName(lang, raw string) string {
	name := strings.TrimSpace(raw)
	if name == "" {
		return name
	}

	switch lang {
	case "java", "kotlin", "csharp":
		// Strip generic type parameters: List<String> → List
		if idx := strings.IndexByte(name, '<'); idx > 0 {
			name = name[:idx]
		}

	case "cpp":
		// Strip template parameters: vector<int> → vector
		if idx := strings.IndexByte(name, '<'); idx > 0 {
			name = name[:idx]
		}
		// For display: keep last segment of namespaced names
		// std::vector → vector  (only for display, full name kept in graph)
		// Note: we don't strip here to preserve qualified names in the graph

	case "ruby":
		// Strip self. prefix: self.create → create
		name = strings.TrimPrefix(name, "self.")

	case "python":
		// Strip self. and cls. prefixes from method calls
		name = strings.TrimPrefix(name, "self.")
		name = strings.TrimPrefix(name, "cls.")
	}

	return name
}
