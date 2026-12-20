package adapters

import (
	"strings"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	sitter "github.com/smacker/go-tree-sitter"
)

// SymbolRule maps a tree-sitter node type to a parser.NodeKind.
type SymbolRule struct {
	NodeType  string          // tree-sitter AST node type (e.g. "class_declaration")
	Kind      parser.NodeKind // semantic kind (e.g. parser.KindClass)
	NameField string          // field name to extract the symbol name (default: "name")
	// RequireField, when set, means the node only counts as a symbol if it has
	// this field (e.g. "body" so C `struct User u;` references are skipped).
	RequireField string
}

// CallRule maps a tree-sitter call node type to callee extraction.
type CallRule struct {
	NodeType  string // e.g. "call_expression", "method_invocation"
	FuncField string // field name for the function/callee (default: "function")
}

// FuncScope defines AST node types that create a new function scope.
type FuncScope struct {
	NodeType  string // e.g. "function_declaration"
	NameField string // field to get the function name
}

// ImportRule defines how to extract import/include paths.
type ImportRule struct {
	NodeType  string // e.g. "import_declaration", "preproc_include"
	PathField string // field containing the import path
}

// LangConfig is the complete table-driven config for a language.
type LangConfig struct {
	SymbolRules []SymbolRule
	CallRules   []CallRule
	FuncScopes  []FuncScope
	ImportRules []ImportRule

	// Capability flags
	SupportsImports bool
	SupportsMacros  bool
}

// ParseOptions controls performance safeguards.
type ParseOptions struct {
	MaxDepth    int   // max AST recursion depth (default: 150)
	MaxFileSize int64 // skip files larger than this in bytes (default: 2MB)
}

// DefaultParseOptions returns safe defaults.
func DefaultParseOptions() ParseOptions {
	return ParseOptions{
		MaxDepth:    150,
		MaxFileSize: 2 * 1024 * 1024, // 2MB
	}
}

// BaseAdapter provides shared walk/extract utilities for all language adapters.
type BaseAdapter struct {
	Config LangConfig
	Opts   ParseOptions
}

// GetNodeRange returns the source range of a tree-sitter node.
func (b *BaseAdapter) GetNodeRange(node *sitter.Node) parser.Range {
	return parser.Range{
		StartLine: int(node.StartPoint().Row) + 1,
		StartCol:  int(node.StartPoint().Column),
		EndLine:   int(node.EndPoint().Row) + 1,
		EndCol:    int(node.EndPoint().Column),
	}
}

// ExtractSymbols walks the AST and extracts symbols based on SymbolRules.
func (b *BaseAdapter) ExtractSymbols(node *sitter.Node, content []byte) []parser.Symbol {
	var symbols []parser.Symbol
	b.walkSymbols(node, content, &symbols, 0, "")
	return symbols
}

func (b *BaseAdapter) extractName(node *sitter.Node, field string, content []byte) string {
	if field == "" {
		// SymbolRule/FuncScope document "name" as the default field.
		field = "name"
	}
	nameNode := node.ChildByFieldName(field)
	if nameNode == nil {
		if field == "" || field == "name" {
			// Fallback: look for common identifier types in children
			for i := 0; i < int(node.ChildCount()); i++ {
				child := node.Child(i)
				t := child.Type()
				if t == "identifier" || t == "type_identifier" || t == "simple_identifier" || t == "field_identifier" || t == "constant" || t == "type_specifier" {
					nameNode = child
					break
				}
				// Look one level deeper for declarators
				if t == "function_declarator" || t == "pointer_declarator" || t == "declarator" {
					for j := 0; j < int(child.ChildCount()); j++ {
						gc := child.Child(j)
						gt := gc.Type()
						if gt == "identifier" || gt == "simple_identifier" || gt == "field_identifier" {
							nameNode = gc
							break
						}
					}
				}
				if nameNode != nil {
					break
				}
			}
		}
	}
	if nameNode != nil {
		return unwrapDeclarator(nameNode).Content(content)
	}
	return ""
}

// unwrapDeclarator descends through C/C++ declarator wrappers such as
// function_declarator, pointer_declarator and parenthesized_declarator so that
// "main()" or "*make_user(int)" yields the underlying identifier "main" / "make_user".
func unwrapDeclarator(n *sitter.Node) *sitter.Node {
	for n != nil && strings.HasSuffix(n.Type(), "declarator") {
		inner := n.ChildByFieldName("declarator")
		if inner == nil {
			break
		}
		n = inner
	}
	return n
}

// isContainerKind reports whether symbols of this kind enclose members.
func isContainerKind(k parser.NodeKind) bool {
	switch k {
	case parser.KindClass, parser.KindStruct, parser.KindInterface, parser.KindModule:
		return true
	}
	return false
}

func (b *BaseAdapter) walkSymbols(node *sitter.Node, content []byte, symbols *[]parser.Symbol, depth int, parent string) {
	if depth > b.Opts.MaxDepth {
		return
	}

	childParent := parent
	nodeType := node.Type()
	for _, rule := range b.Config.SymbolRules {
		if nodeType != rule.NodeType {
			continue
		}
		if rule.RequireField != "" && node.ChildByFieldName(rule.RequireField) == nil {
			break
		}
		name := b.extractName(node, rule.NameField, content)
		if name != "" {
			*symbols = append(*symbols, parser.Symbol{
				Name:       name,
				Kind:       rule.Kind,
				Line:       int(node.StartPoint().Row) + 1,
				Range:      b.GetNodeRange(node),
				ParentName: parent,
			})
			if isContainerKind(rule.Kind) {
				childParent = name
			}
		}
		break
	}

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		b.walkSymbols(child, content, symbols, depth+1, childParent)
	}
}

// ExtractCalls walks the AST and extracts call relationships based on CallRules and FuncScopes.
func (b *BaseAdapter) ExtractCalls(node *sitter.Node, content []byte) []parser.Call {
	var calls []parser.Call
	b.walkCalls(node, content, "", &calls, 0)
	return calls
}

func (b *BaseAdapter) walkCalls(node *sitter.Node, content []byte, currentFunc string, calls *[]parser.Call, depth int) {
	if depth > b.Opts.MaxDepth {
		return
	}

	newFunc := currentFunc
	nodeType := node.Type()

	// Check if this node defines a new function scope
	for _, scope := range b.Config.FuncScopes {
		if nodeType == scope.NodeType {
			name := b.extractName(node, scope.NameField, content)
			if name != "" {
				newFunc = name
			}
			break
		}
	}

	// Check if this node is a call
	for _, rule := range b.Config.CallRules {
		if nodeType == rule.NodeType && newFunc != "" {
			field := rule.FuncField
			if field == "" {
				field = "function"
			}
			funcNode := node.ChildByFieldName(field)
			if funcNode == nil {
				// Fallback: look for identifier or navigation in children
				for i := 0; i < int(node.ChildCount()); i++ {
					child := node.Child(i)
					t := child.Type()
					if t == "identifier" || t == "simple_identifier" || t == "navigation_expression" || t == "member_expression" || t == "selector_expression" {
						funcNode = child
						break
					}
				}
			}

			if funcNode != nil {
				callee := b.resolveCallee(funcNode, content)
				if callee != "" {
					*calls = append(*calls, parser.Call{
						Caller: newFunc,
						Callee: callee,
						Line:   int(node.StartPoint().Row) + 1,
					})
				}
			}

			break
		}
	}

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		b.walkCalls(child, content, newFunc, calls, depth+1)
	}
}

// resolveCallee extracts the callee name from a function reference node.
// Handles both simple identifiers and member/selector expressions.
func (b *BaseAdapter) resolveCallee(funcNode *sitter.Node, content []byte) string {
	switch funcNode.Type() {
	case "identifier", "simple_identifier":
		return funcNode.Content(content)

	// Kotlin/Ruby navigation: app.start()
	case "navigation_expression", "navigation_suffix":
		// Look for the last identifier recursively
		return b.findLastIdentifier(funcNode, content)

	// Python: obj.method()
	case "attribute":
		attrNode := funcNode.ChildByFieldName("attribute")
		if attrNode != nil {
			return attrNode.Content(content)
		}

	// JS/TS: obj.method()
	case "member_expression":
		propNode := funcNode.ChildByFieldName("property")
		if propNode != nil {
			return propNode.Content(content)
		}

	// Go: pkg.Func()
	case "selector_expression":
		fieldNode := funcNode.ChildByFieldName("field")
		if fieldNode != nil {
			return fieldNode.Content(content)
		}

	// Java: obj.method() — field_access or method_invocation children
	case "field_access":
		fieldNode := funcNode.ChildByFieldName("field")
		if fieldNode != nil {
			return fieldNode.Content(content)
		}

	// Rust: self.helper() / p.distance() — callee is the field, not the receiver
	case "field_expression":
		fieldNode := funcNode.ChildByFieldName("field")
		if fieldNode != nil {
			return fieldNode.Content(content)
		}

	// PHP: \App\helper() / Foo\bar(): the callee is the final name segment
	case "qualified_name":
		raw := funcNode.Content(content)
		return raw[strings.LastIndex(raw, `\`)+1:]

	// Rust: path::to::func()
	case "scoped_identifier":
		nameNode := funcNode.ChildByFieldName("name")
		if nameNode != nil {
			return nameNode.Content(content)
		}
	}

	// Fallback: use the raw content if it's short enough
	raw := funcNode.Content(content)
	if len(raw) > 0 && len(raw) < 80 {
		return raw
	}
	return ""
}

func (b *BaseAdapter) findLastIdentifier(node *sitter.Node, content []byte) string {
	for i := int(node.ChildCount()) - 1; i >= 0; i-- {
		child := node.Child(i)
		t := child.Type()
		if t == "identifier" || t == "simple_identifier" || t == "type_identifier" {
			return child.Content(content)
		}
		if name := b.findLastIdentifier(child, content); name != "" {
			return name
		}
	}
	return ""
}
