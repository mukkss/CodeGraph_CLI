package adapters

import (
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/golang"
)

// GoAdapter handles Go source files.
type GoAdapter struct {
	BaseAdapter
}

// NewGoAdapter creates a Go adapter with table-driven config.
func NewGoAdapter() *GoAdapter {
	return &GoAdapter{
		BaseAdapter: BaseAdapter{
			Opts: DefaultParseOptions(),
			Config: LangConfig{
				SupportsImports: true,
				SymbolRules: []SymbolRule{
					{NodeType: "function_declaration", Kind: parser.KindFunction},
					{NodeType: "method_declaration", Kind: parser.KindMethod},
					// Structs/Interfaces are handled via custom logic for nested type_spec
				},
				CallRules: []CallRule{
					{NodeType: "call_expression", FuncField: "function"},
				},
				FuncScopes: []FuncScope{
					{NodeType: "function_declaration"},
					{NodeType: "method_declaration"},
				},
				ImportRules: []ImportRule{
					{NodeType: "import_declaration"},
				},
			},
		},
	}
}

func (a *GoAdapter) Language() *sitter.Language {
	return golang.GetLanguage()
}

// ExtractSymbols overrides BaseAdapter to handle Go's type_declaration nesting.
func (a *GoAdapter) ExtractSymbols(node *sitter.Node, content []byte) []parser.Symbol {
	var symbols []parser.Symbol

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		symbols = append(symbols, a.extractFromNode(child, content, 1)...)
	}

	return symbols
}

// extractReceiverType extracts the type name from a Go method receiver.
// e.g. for `func (e *Engine) ServeHTTP(...)`, returns "Engine".
func (a *GoAdapter) extractReceiverType(node *sitter.Node, content []byte) string {
	recv := node.ChildByFieldName("receiver")
	if recv == nil {
		return ""
	}
	// parameter_list → parameter_declaration → type
	for i := 0; i < int(recv.ChildCount()); i++ {
		param := recv.Child(i)
		if param.Type() != "parameter_declaration" {
			continue
		}
		// The type may be *Type or Type — look for type_identifier
		typeNode := param.ChildByFieldName("type")
		if typeNode == nil {
			continue
		}
		// Handle pointer receivers: *Engine
		if typeNode.Type() == "pointer_type" {
			for j := 0; j < int(typeNode.ChildCount()); j++ {
				c := typeNode.Child(j)
				if c.Type() == "type_identifier" {
					return c.Content(content)
				}
			}
		}
		if typeNode.Type() == "type_identifier" {
			return typeNode.Content(content)
		}
	}
	return ""
}

func (a *GoAdapter) extractFromNode(node *sitter.Node, content []byte, depth int) []parser.Symbol {
	var symbols []parser.Symbol
	if depth > a.Opts.MaxDepth {
		return nil
	}

	switch node.Type() {
	case "function_declaration":
		nameNode := node.ChildByFieldName("name")
		if nameNode != nil {
			symbols = append(symbols, parser.Symbol{
				Name:  nameNode.Content(content),
				Kind:  parser.KindFunction,
				Line:  int(node.StartPoint().Row) + 1,
				Range: a.GetNodeRange(node),
			})
		}
	case "method_declaration":
		nameNode := node.ChildByFieldName("name")
		if nameNode != nil {
			parentType := a.extractReceiverType(node, content)
			symbols = append(symbols, parser.Symbol{
				Name:       nameNode.Content(content),
				Kind:       parser.KindMethod,
				Line:       int(node.StartPoint().Row) + 1,
				Range:      a.GetNodeRange(node),
				ParentName: parentType,
			})
		}
	case "type_declaration":
		// Handle structs and interfaces. A grouped `type ( ... )` block holds
		// several type_spec children, so every named child is inspected.
		for i := 0; i < int(node.NamedChildCount()); i++ {
			typeSpec := node.NamedChild(i)
			if typeSpec == nil || typeSpec.Type() != "type_spec" {
				continue
			}
			nameNode := typeSpec.ChildByFieldName("name")
			typeNode := typeSpec.ChildByFieldName("type")
			if nameNode != nil && typeNode != nil {
				kind := parser.KindStruct
				if typeNode.Type() == "interface_type" {
					kind = parser.KindInterface
				}
				symbols = append(symbols, parser.Symbol{
					Name:  nameNode.Content(content),
					Kind:  kind,
					Line:  int(typeSpec.StartPoint().Row) + 1,
					Range: a.GetNodeRange(typeSpec),
				})
			}
		}
	}

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		symbols = append(symbols, a.extractFromNode(child, content, depth+1)...)
	}

	return symbols
}
