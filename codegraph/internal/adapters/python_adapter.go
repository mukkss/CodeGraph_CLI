package adapters

import (
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/python"
)

// PythonAdapter handles Python source files.
type PythonAdapter struct {
	BaseAdapter
}

// NewPythonAdapter creates a Python adapter with table-driven config.
func NewPythonAdapter() *PythonAdapter {
	return &PythonAdapter{
		BaseAdapter: BaseAdapter{
			Opts: DefaultParseOptions(),
			Config: LangConfig{
				SupportsImports: true,
				SymbolRules: []SymbolRule{
					{NodeType: "function_definition", Kind: parser.KindFunction},
					{NodeType: "class_definition", Kind: parser.KindClass},
				},
				CallRules: []CallRule{
					{NodeType: "call", FuncField: "function"},
				},
				FuncScopes: []FuncScope{
					{NodeType: "function_definition"},
				},
				ImportRules: []ImportRule{
					{NodeType: "import_statement"},
					{NodeType: "import_from_statement"},
				},
			},
		},
	}
}

func (a *PythonAdapter) Language() *sitter.Language {
	return python.GetLanguage()
}
