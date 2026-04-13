package scanner

import (
	"go/ast"
	"go/parser"
	"go/token"
)

type CallEdge struct {
	Caller string
	Callee string
}

func ExtractGoCalls(path string) ([]CallEdge, error) {
	fset := token.NewFileSet()

	node, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, err
	}

	var edges []CallEdge
	currentFunc := ""

	ast.Inspect(node, func(n ast.Node) bool {
		switch x := n.(type) {

		case *ast.FuncDecl:
			currentFunc = x.Name.Name
			return true

		case *ast.CallExpr:
			if currentFunc == "" {
				return true
			}

			switch fun := x.Fun.(type) {

			case *ast.Ident:
				edges = append(edges, CallEdge{
					Caller: currentFunc,
					Callee: fun.Name,
				})

			case *ast.SelectorExpr:
				edges = append(edges, CallEdge{
					Caller: currentFunc,
					Callee: fun.Sel.Name,
				})
			}
		}

		return true
	})

	return edges, nil
}