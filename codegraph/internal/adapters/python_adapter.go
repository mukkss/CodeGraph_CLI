package adapters

import (
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/python"
)

type PythonAdapter struct{}

func (a *PythonAdapter) Language() *sitter.Language {
	return python.GetLanguage()
}

func (a *PythonAdapter) ExtractSymbols(node *sitter.Node, content []byte) []parser.Symbol {
	var symbols []parser.Symbol
	a.walkSymbols(node, content, &symbols)
	return symbols
}

func (a *PythonAdapter) walkSymbols(node *sitter.Node, content []byte, symbols *[]parser.Symbol) {
	switch node.Type() {
	case "function_definition":
		nameNode := node.ChildByFieldName("name")
		if nameNode != nil {
			*symbols = append(*symbols, parser.Symbol{
				Name:  nameNode.Content(content),
				Kind:  parser.KindFunction,
				Line:  int(node.StartPoint().Row) + 1,
				Range: a.getNodeRange(node),
			})
		}
	case "class_definition":
		nameNode := node.ChildByFieldName("name")
		if nameNode != nil {
			*symbols = append(*symbols, parser.Symbol{
				Name:  nameNode.Content(content),
				Kind:  parser.KindClass,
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

func (a *PythonAdapter) ExtractCalls(node *sitter.Node, content []byte) []parser.Call {
	var calls []parser.Call
	a.walkCalls(node, content, "", &calls)
	return calls
}

func (a *PythonAdapter) walkCalls(node *sitter.Node, content []byte, currentFunc string, calls *[]parser.Call) {
	newFunc := currentFunc
	if node.Type() == "function_definition" {
		nameNode := node.ChildByFieldName("name")
		if nameNode != nil {
			newFunc = nameNode.Content(content)
		}
	}

	if node.Type() == "call" && newFunc != "" {
		funcNode := node.ChildByFieldName("function")
		if funcNode != nil {
			callee := ""
			switch funcNode.Type() {
			case "identifier":
				callee = funcNode.Content(content)
			case "attribute":
				// Handle obj.method()
				attrNode := funcNode.ChildByFieldName("attribute")
				if attrNode != nil {
					callee = attrNode.Content(content)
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

func (a *PythonAdapter) getNodeRange(node *sitter.Node) parser.Range {
	return parser.Range{
		StartLine: int(node.StartPoint().Row) + 1,
		StartCol:  int(node.StartPoint().Column),
		EndLine:   int(node.EndPoint().Row) + 1,
		EndCol:    int(node.EndPoint().Column),
	}
}
