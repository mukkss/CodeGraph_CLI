package adapters

import (
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
)

// TypeScriptAdapter handles TypeScript and JavaScript source files.
type TypeScriptAdapter struct {
	BaseAdapter
}

// NewTypeScriptAdapter creates a TypeScript adapter with table-driven config.
func NewTypeScriptAdapter() *TypeScriptAdapter {
	return &TypeScriptAdapter{
		BaseAdapter: BaseAdapter{
			Opts: DefaultParseOptions(),
			Config: LangConfig{
				SupportsImports: true,
				SymbolRules: []SymbolRule{
					{NodeType: "function_declaration", Kind: parser.KindFunction},
					{NodeType: "method_definition", Kind: parser.KindMethod},
					{NodeType: "class_declaration", Kind: parser.KindClass},
					{NodeType: "interface_declaration", Kind: parser.KindInterface},
				},
				CallRules: []CallRule{
					{NodeType: "call_expression", FuncField: "function"},
				},
				FuncScopes: []FuncScope{
					{NodeType: "function_declaration"},
					{NodeType: "method_definition"},
				},
				ImportRules: []ImportRule{
					{NodeType: "import_statement"},
				},
			},
		},
	}
}

func (a *TypeScriptAdapter) Language() *sitter.Language {
	return typescript.GetLanguage()
}

func (a *TypeScriptAdapter) ExtractSymbols(node *sitter.Node, content []byte) []parser.Symbol {
	var symbols []parser.Symbol
	a.walkSymbols(node, content, &symbols)
	return symbols
}

func (a *TypeScriptAdapter) walkSymbols(node *sitter.Node, content []byte, symbols *[]parser.Symbol) {
	switch node.Type() {
	case "function_declaration":
		nameNode := node.ChildByFieldName("name")
		if nameNode != nil {
			*symbols = append(*symbols, parser.Symbol{
				Name:  nameNode.Content(content),
				Kind:  parser.KindFunction,
				Line:  int(node.StartPoint().Row) + 1,
				Range: a.getNodeRange(node),
			})
		}
	case "class_declaration":
		nameNode := node.ChildByFieldName("name")
		if nameNode != nil {
			*symbols = append(*symbols, parser.Symbol{
				Name:  nameNode.Content(content),
				Kind:  parser.KindClass,
				Line:  int(node.StartPoint().Row) + 1,
				Range: a.getNodeRange(node),
			})
		}
	case "method_definition":
		nameNode := node.ChildByFieldName("name")
		if nameNode != nil {
			*symbols = append(*symbols, parser.Symbol{
				Name:  nameNode.Content(content),
				Kind:  parser.KindMethod,
				Line:  int(node.StartPoint().Row) + 1,
				Range: a.getNodeRange(node),
			})
		}
	}

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		a.walkSymbols(child, content, symbols)
	}
}

func (a *TypeScriptAdapter) ExtractCalls(node *sitter.Node, content []byte) []parser.Call {
	var calls []parser.Call
	a.walkCalls(node, content, "", &calls)
	return calls
}

func (a *TypeScriptAdapter) walkCalls(node *sitter.Node, content []byte, currentFunc string, calls *[]parser.Call) {
	newFunc := currentFunc
	if node.Type() == "function_declaration" || node.Type() == "method_definition" {
		nameNode := node.ChildByFieldName("name")
		if nameNode != nil {
			newFunc = nameNode.Content(content)
		}
	}

	if node.Type() == "call_expression" && newFunc != "" {
		funcNode := node.ChildByFieldName("function")
		if funcNode != nil {
			callee := ""
			switch funcNode.Type() {
			case "identifier":
				callee = funcNode.Content(content)
			case "member_expression":
				// Handle obj.method()
				propertyNode := funcNode.ChildByFieldName("property")
				if propertyNode != nil {
					callee = propertyNode.Content(content)
				}
			}

			if callee != "" {
				*calls = append(*calls, parser.Call{
					Caller: newFunc,
					Callee: callee,
					Line:   int(node.StartPoint().Row) + 1,
				})
			}
		}
	}

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		a.walkCalls(child, content, newFunc, calls)
	}
}

func (a *TypeScriptAdapter) getNodeRange(node *sitter.Node) parser.Range {
	return parser.Range{
		StartLine: int(node.StartPoint().Row) + 1,
		StartCol:  int(node.StartPoint().Column),
		EndLine:   int(node.EndPoint().Row) + 1,
		EndCol:    int(node.EndPoint().Column),
	}
}
