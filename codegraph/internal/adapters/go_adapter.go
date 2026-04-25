package adapters

import (
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/golang"
)

type GoAdapter struct{}

func (a *GoAdapter) Language() *sitter.Language {
	return golang.GetLanguage()
}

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
				Range: a.getNodeRange(node),
			})
		}
	case "method_declaration":
		nameNode := node.ChildByFieldName("name")
		if nameNode != nil {
			symbols = append(symbols, parser.Symbol{
				Name:  nameNode.Content(content),
				Kind:  parser.KindMethod,
				Line:  int(node.StartPoint().Row) + 1,
				Range: a.getNodeRange(node),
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
					Range: a.getNodeRange(node),
				})
			}
		}
	}

	// Recurse for nested symbols if necessary (e.g. methods inside types? no, methods are top level in Go)
	// But maybe there are nested functions (though not common in Go at top level)
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		symbols = append(symbols, a.extractFromNode(child, content)...)
	}

	return symbols
}

func (a *GoAdapter) ExtractCalls(node *sitter.Node, content []byte) []parser.Call {
	var calls []parser.Call
	a.walkCalls(node, content, "", &calls)
	return calls
}

func (a *GoAdapter) walkCalls(node *sitter.Node, content []byte, currentFunc string, calls *[]parser.Call) {
	newFunc := currentFunc
	if node.Type() == "function_declaration" || node.Type() == "method_declaration" {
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
			case "selector_expression":
				// Handle pkg.Func() or receiver.Method()
				fieldNode := funcNode.ChildByFieldName("field")
				if fieldNode != nil {
					callee = fieldNode.Content(content)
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

func (a *GoAdapter) getNodeRange(node *sitter.Node) parser.Range {
	return parser.Range{
		StartLine: int(node.StartPoint().Row) + 1,
		StartCol:  int(node.StartPoint().Column),
		EndLine:   int(node.EndPoint().Row) + 1,
		EndCol:    int(node.EndPoint().Column),
	}
}
