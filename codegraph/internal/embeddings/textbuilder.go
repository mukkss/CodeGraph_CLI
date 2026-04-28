package embeddings

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

// NodeText holds a symbol and the text that will be embedded.
type NodeText struct {
	QualifiedName string // "file_path::symbol_name" — the unique storage key
	Kind          string
	FilePath      string
	Text          string
	ContentHash   string // SHA-256 of Text, used for incremental skip
}

// BuildNodeTexts loads all symbols from the graph and generates
// a structured text description for each one.
func BuildNodeTexts() ([]NodeText, error) {
	symbols, err := store.ListSymbols()
	if err != nil {
		return nil, fmt.Errorf("failed to load symbols: %w", err)
	}

	var nodes []NodeText
	for _, s := range symbols {
		text := buildText(s.Name, s.Kind, s.Path)
		nodes = append(nodes, NodeText{
			QualifiedName: qualifiedName(s.Path, s.Name),
			Kind:          s.Kind,
			FilePath:      s.Path,
			Text:          text,
			ContentHash:   hashText(text),
		})
	}

	return nodes, nil
}

// qualifiedName creates a stable unique key for a symbol.
func qualifiedName(filePath, name string) string {
	return filePath + "::" + name
}

// buildText generates a structured, human-readable description of a symbol.
// This text is what gets embedded — its quality directly affects search quality.
func buildText(name, kind, filePath string) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("%s: %s\n", capitalize(kind), name))
	sb.WriteString(fmt.Sprintf("File: %s\n", filePath))

	// Enrich functions/methods with their call relationships
	if kind == "function" || kind == "method" {
		callees, _ := store.GetCallees(name)
		if len(callees) > 0 {
			// Limit to avoid extremely long texts
			if len(callees) > 10 {
				callees = callees[:10]
			}
			sb.WriteString(fmt.Sprintf("Calls: %s\n", strings.Join(callees, ", ")))
		}
	}

	// For structs/classes, list their methods
	if kind == "struct" || kind == "class" || kind == "interface" {
		methods, _ := store.GetCallees(name)
		if len(methods) > 0 {
			if len(methods) > 10 {
				methods = methods[:10]
			}
			sb.WriteString(fmt.Sprintf("Members: %s\n", strings.Join(methods, ", ")))
		}
	}

	return sb.String()
}

func capitalize(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func hashText(text string) string {
	h := sha256.Sum256([]byte(text))
	return hex.EncodeToString(h[:])
}
