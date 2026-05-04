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
		symbols = append(symbols, a.extractFromNode(child, content)...)
	}

	return symbols
}

func (a *GoAdapter) extractFromNode(node *sitter.Node, content []byte) []parser.Symbol {
	var symbols []parser.Symbol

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
			symbols = append(symbols, parser.Symbol{
				Name:  nameNode.Content(content),
				Kind:  parser.KindMethod,
				Line:  int(node.StartPoint().Row) + 1,
				Range: a.GetNodeRange(node),
			})
		}
	case "type_declaration":
		// Handle structs and interfaces
		typeSpec := node.NamedChild(0)
		if typeSpec != nil && typeSpec.Type() == "type_spec" {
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
					Line:  int(node.StartPoint().Row) + 1,
					Range: a.GetNodeRange(node),
				})
			}
		}
	}

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		symbols = append(symbols, a.extractFromNode(child, content)...)
	}

	return symbols
}
