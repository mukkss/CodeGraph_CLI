package parser

import (
	"context"
	"fmt"

	sitter "github.com/smacker/go-tree-sitter"
)

// NodeKind represents the type of symbol
type NodeKind string

const (
	KindFunction  NodeKind = "function"
	KindMethod    NodeKind = "method"
	KindClass     NodeKind = "class"
	KindStruct    NodeKind = "struct"
	KindInterface NodeKind = "interface"
	KindModule    NodeKind = "module"
	KindImport    NodeKind = "import"
)

// Symbol represents an extracted code entity
type Symbol struct {
	Name       string
	Kind       NodeKind
	Line       int
	Range      Range
	File       string
	ParentName string   // enclosing class/struct name, empty for top-level symbols
	Children   []Symbol
}

// Range represents the location in the file
type Range struct {
	StartLine int
	StartCol  int
	EndLine   int
	EndCol    int
}

// Call represents a function call relationship
type Call struct {
	Caller string
	Callee string
	Line   int
	File   string
}

// LanguageAdapter defines the interface for language-specific parsing
type LanguageAdapter interface {
	Language() *sitter.Language
	ExtractSymbols(node *sitter.Node, content []byte) []Symbol
	ExtractCalls(node *sitter.Node, content []byte) []Call
}

// Engine handles multi-language parsing using tree-sitter
type Engine struct {
	adapters map[string]LanguageAdapter
}

func NewEngine() *Engine {
	return &Engine{
		adapters: make(map[string]LanguageAdapter),
	}
}

func (e *Engine) RegisterAdapter(lang string, adapter LanguageAdapter) {
	e.adapters[lang] = adapter
}

func (e *Engine) Parse(ctx context.Context, lang, path string, content []byte) (symbols []Symbol, calls []Call, err error) {
	// Graceful fallback: recover from panics in tree-sitter grammars
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("parser panic for %s (%s): %v", path, lang, r)
			symbols = nil
			calls = nil
		}
	}()

	adapter, ok := e.adapters[lang]
	if !ok {
		return nil, nil, fmt.Errorf("unsupported language: %s", lang)
	}

	parser := sitter.NewParser()
	parser.SetLanguage(adapter.Language())

	tree, parseErr := parser.ParseCtx(ctx, nil, content)
	if parseErr != nil {
		return nil, nil, fmt.Errorf("failed to parse %s: %w", path, parseErr)
	}

	root := tree.RootNode()

	symbols = adapter.ExtractSymbols(root, content)
	calls = adapter.ExtractCalls(root, content)

	return symbols, calls, nil
}

