package scanner

import (
	"go/ast"
	"go/parser"
	"go/token"
)

type Symbol struct {
	Name string
	Kind string
	Line int
}

func ExtractGoSymbols(path string) ([]Symbol, error) {
	fset := token.NewFileSet()

	node, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var symbols []Symbol

	for _, decl := range node.Decls {
		switch d := decl.(type) {

		case *ast.FuncDecl:
			kind := "function"

			if d.Recv != nil {
				kind = "method"
			}

			symbols = append(symbols, Symbol{
				Name: d.Name.Name,
				Kind: kind,
				Line: fset.Position(d.Pos()).Line,
			})

		case *ast.GenDecl:
			for _, spec := range d.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}

				kind := "type"

				switch ts.Type.(type) {
				case *ast.StructType:
					kind = "struct"
				case *ast.InterfaceType:
					kind = "interface"
				}

				symbols = append(symbols, Symbol{
					Name: ts.Name.Name,
					Kind: kind,
					Line: fset.Position(ts.Pos()).Line,
				})
			}
		}
	}

	return symbols, nil
}